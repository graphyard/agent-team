

# The guard of one member: a PreToolUse hook for Bash, Monitor, Read, Grep,
# Edit, Write and NotebookEdit. It prints a deny decision or nothing, and never allows a
# call. The constants MEMBER, STATE, GIT_CLASS, ROOT, WORK, SESSION_DIR and
# START come before the shared part.
import copy
import faulthandler
import fnmatch
import functools
import itertools
import math

FILE_TOOLS = {"Edit": "file_path", "Write": "file_path", "NotebookEdit": "notebook_path"}
READ_TOOLS = {"Read": "file_path", "Grep": "path"}
SHELL_TOOLS = ("Bash", "Monitor")

COORDINATOR = "coordinator"
CD = ("cd", "pushd", "popd")
SHELLS = ("sh", "bash", "zsh", "dash", "ksh")
SETTERS = ("export", "declare", "typeset", "readonly", "local", "unset")


class Refusal(Exception):
    def __init__(self, rule, why):
        super().__init__(why)
        # The advice ends the refusal of a given reading.
        self.rule, self.advice = rule, FROM_VALUE


def unreadable(why):
    return Refusal("parse", "the guard cannot read this command: %s. Write it in a simpler form" % why)


# Reading a command as bash splits it.

OPERATORS = (
    ";;&", ";;", ";&", "&&", "||", "|&", "&>>", "&>", "<<<", "<<-", "<<", "<&", "<>", ">>", ">&", ">|",
    "<", ">", "&", ";", "|", "(", ")", "\n",
)
REDIRECTS = ("&>>", "&>", "<<<", "<<-", "<<", "<&", "<>", ">>", ">&", ">|", "<", ">")
WRITES = ("&>>", "&>", "<>", ">>", ">&", ">|", ">")
READS = ("<<<", "<&", "<>", "<")
WORD_END = " \t\n;&|()<>"
# The keywords that start a compound command, with the one that closes its list.
OPENERS = {"{": "}", "if": "fi", "while": "done", "until": "done", "for": "done", "select": "done"}
CLOSERS = ("}", "fi", "done", "esac")
SKIPPED = ("then", "elif", "else", "do", "!", "time", "coproc")
# The start of a word that gives a variable a value: its name, an index and the + of +=.
ASSIGNMENT_WORD = re.compile(r"([A-Za-z_][A-Za-z0-9_]*)(\[[^\]]*\])?(\+?)=")
FD = re.compile(r"(\d+|\{[A-Za-z_][A-Za-z0-9_]*\})(?=[<>])")
PARAMETER = re.compile(r"[A-Za-z_][A-Za-z0-9_]*|[0-9@*#?$!-]")
ESCAPE = re.compile(r"\\(x[0-9A-Fa-f]{1,2}|u[0-9A-Fa-f]{1,4}|U[0-9A-Fa-f]{1,8}|c.|[0-7]{1,3}|.)", re.S)
ESCAPES = {"a": "\a", "b": "\b", "e": "\x1b", "E": "\x1b", "f": "\f", "n": "\n", "r": "\r", "t": "\t",
           "v": "\v", "\\": "\\", "'": "'", '"': '"', "?": "?"}


def unescape(match):
    code = match.group(1)
    if code[0] == "c" and len(code) > 1:
        return chr(ord(code[1]) & 0x1F)
    if code[0] in "xuU" and len(code) > 1:
        number = int(code[1:], 16)
        return chr(number) if number < 0xD800 or 0xDFFF < number < 0x110000 else "\ufffd"
    if code[0] in "01234567":
        return chr(int(code, 8) & 0xFF)
    return ESCAPES.get(code, "\\" + code)


class Word:
    """One word of a command.

    value is the text after quote removal, with each expansion as written.
    bare holds the unquoted characters, and a zero byte for a quoted one.
    built is true when a variable, a substitution, a glob or a brace
    expansion builds the word. parts holds the pieces of value, each with its
    character of bare, or with UNKNOWN for an expansion. texts holds the
    variables whose value the call shows (see set_texts). splits holds
    the places in parts of each expansion outside quotes: bash splits its value at
    a blank (see split_words). known is true when the call surely gives each
    expansion its value (see mark_known). whole is the word as written, when
    split_words or give made this one of it. raw is the text of the call for the word, or None.
    open is true when the guard does not have the whole text of the word: a word of a given
    reading is built, and open only when a part of it is not known. choice holds the values
    of the variables in a given reading (see give).
    """

    def __init__(self, value, bare, expanded, quoted, parts, texts, splits=(), raw=None):
        self.value, self.bare, self.quoted, self.splits, self.raw = value, bare, quoted, splits, raw
        self.parts, self.texts = parts, texts
        glob = "*" in bare or "?" in bare or "]" in bare[bare.find("[") + 1:] and "[" in bare
        self.known, self.whole = not expanded, self
        self.built = expanded or glob or "{" in bare and first_brace([(char, char != "\0") for char in bare]) is not None
        self.open, self.choice = self.built, {}

    def keyword(self):
        return self.value if not self.quoted else None


def shown(word):
    """Return the text of word for a reason, with each value masked."""
    return mask(word.value)


class Command:
    """One simple command, and the redirections of a compound command.

    scope names the subshells and substitutions that hold it. fed is true when
    a pipe, or a redirection of a compound command around it, gives it input.
    hidden is true when it is part of a pipe or a substitution, or its output
    goes into a file. filed is true when a redirection sends its output into a
    file or an open descriptor. lent is true when a redirection sends its output
    to descriptor 0 or 2, and strays when one sends descriptor 0 or 2 into a file.
    readers holds the commands of the same call that get its output. assigned holds
    the assignments before its first word. lists names the lists of commands that
    hold it. sure is false when bash can skip it, or runs it in another shell,
    although it runs its list. globs is true when the text of its call names a
    setting of globs, or can change a variable that it does not name (see set_texts).
    written holds the words before set_texts splits them. loop is the variable of a for or
    select loop whose list the words hold. sets holds each ${x:=text} and ${x=text} that the
    parser read since the command before, as the name and the text.
    """

    def __init__(self, scope, words=()):
        self.scope, self.fed, self.background, self.hidden, self.filed = scope, False, False, False, False
        self.words = self.written = list(words)
        self.redirects, self.assigned, self.readers, self.loop, self.sets = [], [], [], "", []
        self.lent = self.strays = False
        self.lists, self.sure = (), True
        self.globs = False


# An index in an assignment, an index, a place or a name from a variable in ${ }, and an operator of [[ ]], where bash
# calculates.
INDEX = re.compile(r"\w*\[(?![@*]\]|\d+\])[^\]]*\]?.*=", re.S)
PLACE = re.compile(r"[!#]?\w+(?:\[(?![@*]\]|\d+\])|:(?![-=?+]|\s*\d+(?::\d+)?\}))|!\w+(?!\w|\[|[*@]\})|.*@P\}", re.S)
CALCULATES = ("-eq", "-ne", "-lt", "-le", "-gt", "-ge", "-v")
# The words of [[ ]] with an operand behind them: ! and the operators with one operand.
UNARY = re.compile("!|-[abcdefghknoprstuvwxzGLNORS]")
# The rest of an index behind its first blank or operator, when nothing in it starts a comment, a quote or a list.
PLAIN_INDEX = re.compile(r"[\w\t $+*/%<>?:^~,=&|!.-]*\]")
CONTINUED = "\\\n"
# A text in which each continued line is one for bash: it has no start of a comment or of single quotes, and no other
# escape.
JOINABLE = re.compile(r"(?:[^'#\\]+|\\\n)*")
# An operator, or the start of an expansion, from its first character on.
OPERATOR_PAIR = re.compile(r"&[&>]|\|[|&]|;[;&]|<[<&>(]|>[>&|(]|\(\(|\$[({'\"]|\d[<>]")


class Parser:
    """unsure is true when the text has a coprocess, or arithmetic outside a
    substitution in backquotes: each can set a variable that the text does not name.

    text loses each continued line before the parser reads the token there, as in
    bash. So it keeps those of a comment and of single quotes, and only those. joined
    holds the place of each one that is gone, and clean the end of the text that has
    none. others holds the texts with a continued line that bash reads one more time,
    without it: a substitution in backquotes, and a text in single quotes, which can be
    the script of a trap.

    no_comments is true in a substitution that starts with ((, where bash reads none.
    loop and sets are for the next command (see Command)."""

    def __init__(self, text, commands, scopes, texts):
        self.text, self.pos, self.commands, self.scopes, self.texts = text, 0, commands, scopes, texts
        self.lists, self.unsure, self.no_comments = (), False, False
        self.joined, self.clean, self.others = [], 0, []
        self.loop, self.sets = "", []

    def inner(self, scope):
        return scope + (next(self.scopes),)

    def join(self, start):
        """Take the continued lines out of the text from start on, up to the next
        character that can start a comment, single quotes or an escape. Refuse one
        inside an operator: such a call is hard to read."""
        if start < self.clean:
            return
        end = JOINABLE.match(self.text, start).end()
        pieces = self.text[start:end].split(CONTINUED)
        self.clean = start
        for piece in pieces[:-1]:
            self.clean += len(piece)
            self.joined.append(self.clean)
        self.clean += len(pieces[-1])
        if len(pieces) > 1:
            self.text = self.text[:start] + "".join(pieces) + self.text[end:]
            if any(OPERATOR_PAIR.match(self.text, p - 1) for p in self.splits(start, self.clean + 1) if p > 0):
                raise unreadable("a line ends inside an operator")

    def at(self, prefix):
        self.join(self.pos)
        return self.text.startswith(prefix, self.pos)

    def next(self):
        self.join(self.pos)
        return self.text[self.pos:self.pos + 1]

    def splits(self, start, end):
        """Return the places of the continued lines that are gone from start to end."""
        return [p for p in self.joined if start <= p < end]

    def read_again(self, text):
        """Keep a text in single quotes with its lines joined."""
        if CONTINUED in text:
            self.others.append(joined_lines(text))

    def written(self, start):
        """Return the text from start to here as the call has it, with its continued
        lines. So the guard takes no value for an expansion that has one."""
        places = [start] + self.splits(start + 1, self.pos) + [self.pos]
        return CONTINUED.join(self.text[a:b] for a, b in zip(places, places[1:]))

    def skip(self, newlines=False):
        """Skip blanks and comments between two tokens."""
        while self.pos < len(self.text):
            if self.next() in (" ", "\t") or newlines and self.next() == "\n":
                self.pos += 1
            elif self.next() == "#":
                if self.no_comments:
                    raise Refusal("parse", "it has a comment behind `((`, where bash reads none. Write `( (` with a blank")
                end = self.text.find("\n", self.pos)
                if end > 0 and self.text[end - 1] == "\\":
                    raise Refusal("parse", "a comment ends in a backslash, so the next line looks like a part of it, and in "
                                  "some places bash takes it so. Write the comment with no backslash at its end")
                self.pos = len(self.text) if end < 0 else end
            else:
                return

    def operator(self):
        """Return the operator here, or None. <( and >( start a word."""
        if self.at("<(") or self.at(">("):
            return None
        return next((op for op in OPERATORS if self.at(op)), None)

    def at_quote(self):
        """Report whether a quoted text starts here."""
        return self.next() in ("'", '"') or self.at("$'") or self.at('$"')

    def feed(self, first):
        """Give input to the commands from first on."""
        for command in self.commands[first:]:
            command.fed = True

    def hide(self, first):
        """Mark the commands from first on as hidden."""
        for command in self.commands[first:]:
            command.hidden = True

    def substitution(self, ends, scope, parser=None):
        """Read the commands of a substitution. Their output goes to the
        command that holds it."""
        first = len(self.commands)
        (parser or self).read_list(ends, self.inner(scope))
        self.hide(first)

    def parenthesized(self, scope, no_comments):
        """Read a substitution whose first two characters are here, up to its )."""
        outer = self.no_comments
        self.pos += 2
        self.no_comments = no_comments or self.next() == "("
        self.substitution((")",), scope)
        self.no_comments = outer

    def read_list(self, ends, scope):
        """Read the commands of a list up to one of ends, and return it. None is
        the end of the text."""
        outer = self.lists
        self.lists = self.inner(outer)
        try:
            return self.read_commands(ends, scope)
        finally:
            self.lists = outer

    def read_commands(self, ends, scope):
        pipe, chained, start, chain = False, False, 0, 0
        while True:
            self.skip()
            if self.pos >= len(self.text):
                if None in ends:
                    return None
                raise unreadable("it ends too early")
            op = self.operator()
            if op and op in ends:
                self.pos += len(op)
                return op
            if op in ("\n", ";"):
                self.pos += 1
                pipe = False
                continue
            before, start, depth = start, len(self.commands), len(self.lists)
            chain = chain if pipe or chained else start
            closer = self.command(ends, scope)
            self.lists = self.lists[:depth]
            if pipe:
                for command in self.commands[before:start]:
                    command.readers += self.commands[start:]
            if closer:
                return closer
            if pipe:
                self.feed(start)
            self.skip()
            op = self.operator()
            if pipe or op in ("|", "|&"):
                self.hide(start)
            # bash runs the whole list of && and || that & ends in a shell of its own.
            for command in self.commands[chain if op == "&" else start:]:
                if command.lists == self.lists and (pipe or chained or op in ("|", "|&", "&")):
                    command.sure = False
            pipe, chained = op in ("|", "|&"), op in ("&&", "||")
            if pipe or chained:
                self.pos += len(op)
                self.skip(newlines=True)
            elif op == "&":
                self.pos += 1
                for command in self.commands[start:]:
                    command.background = True
            elif op not in ends and op not in ("\n", ";", None):
                raise unreadable("%s is not expected" % op)
            elif op is None and self.pos < len(self.text):
                raise unreadable("two commands have no operator between them")

    def command(self, ends, scope):
        """Read one command, simple or compound. Return the word of ends that
        closes the list, else None."""
        while True:
            self.skip()
            if self.at("((") and self.arithmetic(self.pos + 2, scope):
                return self.redirections(len(self.commands), scope)
            op = self.operator()
            if op == "(":
                self.pos += 1
                return self.group(")", self.inner(scope), scope)
            if op in REDIRECTS or FD.match(self.text, self.pos):
                self.simple(scope)
                return None
            if op is not None or self.pos >= len(self.text):
                if op in (None, "\n", ";"):
                    return None
                raise unreadable("%s is not expected" % op)
            # A keyword has no expansion, so reading it adds no command. Each
            # other word is the first one of a simple command.
            first = self.word(scope, arrays=True)
            keyword = first.keyword()
            if keyword in CLOSERS:
                if keyword not in ends:
                    raise unreadable("%s has no start" % keyword)
                return keyword
            if keyword in OPENERS:
                if keyword in ("for", "select"):
                    self.loop_head(scope)
                return self.group(OPENERS[keyword], scope, scope)
            if keyword == "case":
                start = len(self.commands)
                self.case(scope)
                return self.redirections(start, scope)
            if keyword == "[[":
                self.condition(scope)
                return self.redirections(len(self.commands), scope)
            if keyword in SKIPPED:
                if keyword in ("elif", "else"):
                    self.lists = self.inner(self.lists[:-1])
                elif keyword == "coproc":
                    self.lists, self.unsure = self.inner(self.lists), True
                elif keyword == "time":
                    self.skip()
                    if self.at("-p"):
                        self.pos += 2
                        if self.next() not in WORD_END:
                            raise Refusal("parse", "it has more text behind `time -p`. Write a blank behind `-p`")
                        self.skip()
                    if re.match(r"--\s", self.text[self.pos:self.pos + 3]):
                        self.pos += 2
                continue
            if keyword == "function":
                self.skip()
                self.word(scope)
                self.parentheses()
                continue
            if not self.simple(scope, first):
                return None
            self.lists = self.inner(self.lists)  # The body of a function.

    def group(self, closer, scope, outer):
        """Read the list of a compound command and its redirections."""
        start = len(self.commands)
        self.read_list((closer,), scope)
        return self.redirections(start, outer)

    def redirections(self, first, scope):
        """Read the redirections after a compound command, which hold the
        commands from first on."""
        command, end = Command(scope), len(self.commands)
        while self.redirect(command):
            pass
        for inner in self.commands[end:]:
            inner.readers += self.commands[first:end]
        if command.redirects:
            if any(op in READS for op, _ in command.redirects):
                self.feed(first)
            if command.hidden:
                self.hide(first)
            for held in self.commands[first:]:
                held.filed = held.filed or command.filed
                held.lent = held.lent or command.lent
            self.keep(command)
        return None

    def keep(self, command):
        """Add command to the commands of the text."""
        command.sets, self.sets = self.sets, []
        self.commands.append(command)

    def redirect(self, command):
        """Read one redirection into command. Return False when none is here."""
        self.skip()
        start = self.pos
        fd = FD.match(self.text, self.pos)
        if fd:
            self.pos = fd.end()
        op = self.operator()
        if op not in REDIRECTS:
            self.pos = start
            return False
        if op in ("<<", "<<-"):
            raise Refusal("heredoc", "do not use a heredoc. Write the file with the Write tool; "
                          "for a commit message, use `git commit -F <file>`")
        self.pos += len(op)
        self.skip()
        target = self.word(command.scope)
        command.redirects.append((op, target))
        number = fd.group(1) if fd else "0" if op == "<>" else "1"
        # A descriptor over 2 is one that the call or the command opened, for example on a file.
        device = bool(DEVICE.fullmatch(target.value) or op == ">&" and re.fullmatch("[012]?-?", target.value))
        if op in WRITES:
            if number == "1":
                command.hidden = command.hidden or op != "<>" and writes_file(op, target)
                command.filed = not device
                command.lent = bool(re.fullmatch(r"[02]-?|/dev/(stderr|fd/[02])", target.value))
            # &> and >& send descriptor 2 too.
            if not device and (number in ("0", "2") or "&" in op):
                command.strays = True
        return True

    def parentheses(self):
        """Skip the () of a function definition."""
        match = re.compile(r"[ \t]*\([ \t]*\)").match(self.text, self.pos)
        if match:
            self.pos = match.end()
            self.skip(newlines=True)
        return bool(match)

    def simple(self, scope, first=None):
        """Read a simple command, whose first word is first when the caller
        read it. Return True when it was the name of a function definition,
        whose body comes next."""
        command, start = Command(scope), len(self.commands)
        command.lists = self.lists
        if first:
            self.add(command, first)
            # A loop can have no list. Then the next command is one of its body.
            command.loop, self.loop = self.loop if first.keyword() == "in" else "", ""
        while True:
            self.skip()
            if self.redirect(command):
                continue
            if len(command.words) == 1 and self.parentheses():
                return True
            if self.pos >= len(self.text) or self.operator():
                break
            self.add(command, self.word(scope, arrays=True))
        if command.words or command.redirects or command.assigned:
            for inner in self.commands[start:]:
                inner.readers.append(command)
            self.keep(command)
        return False

    def check_index(self, word):
        """Refuse an index that word opens and does not close, but for a plain rest. bash reads
        an index as one text, also with a # or a ( in it."""
        opened = word.bare.count("[")
        if opened > word.bare.count("]") and (opened > 1 or not PLAIN_INDEX.match(self.text, self.pos)):
            raise Refusal("parse", "bash takes the index of an assignment as text. Put it in quotes, as in `a[\"x y\"]=1`")

    def add(self, command, word):
        if not command.words and re.match(r"\w+\[", word.bare):
            self.check_index(word)
        if not command.words and ASSIGNMENT_WORD.match(word.bare):
            command.assigned.append(word)
            if INDEX.match(word.value):
                self.unsure = True
        else:
            command.words.append(word)
            # {x[...]} before a redirection has an index too.
            if word.value.startswith("{") and "[" in word.value:
                self.unsure = True

    def word(self, scope, arrays=False):
        """Read one word. With arrays, name=( starts an array."""
        value, kinds = [], []
        expanded, quoted, splits = False, False, []
        start = self.pos
        while self.pos < len(self.text):
            here = self.pos
            char = self.next()
            if char in "<>" and self.text.startswith("(", self.pos + 1):
                self.parenthesized(scope, self.no_comments)
            elif char == "(" and arrays and ASSIGNMENT_WORD.fullmatch("".join(kinds)):
                self.pos += 1
                self.array(scope)
            elif char in WORD_END:
                break
            elif char == "\\":
                value.append(self.text[self.pos + 1:self.pos + 2])
                kinds.append("\0")
                quoted = True
                self.pos += 2
                continue
            elif self.at_quote():
                for text, kind in self.quoted(scope):
                    value.append(text)
                    kinds.append(kind)
                    expanded = expanded or kind == UNKNOWN
                quoted = True
                continue
            elif char == "`":
                self.backquote(scope)
            elif char == "$" and self.dollar(scope):
                pass
            else:
                value.append(char)
                kinds.append(char)
                self.pos += 1
                continue
            # An expansion: the word keeps it as written.
            expanded = True
            splits.append(len(value))
            value.append(self.written(here))
            kinds.append(UNKNOWN)
        if self.pos == start:
            raise unreadable("a word is missing")
        return Word("".join(value), "".join(kinds).replace(UNKNOWN, "\0"), expanded, quoted, list(zip(value, kinds)),
                    self.texts, splits, self.text[start:self.pos])

    def quoted(self, scope):
        """Read '...', $'...', "..." or $"...". Return its pieces, as the parts
        of a Word."""
        if self.at("$'"):
            match = re.compile(r"\$'((?:\\.|[^\\'])*)'", re.S).match(self.text, self.pos)
            if not match:
                raise unreadable("a quote is open")
            self.pos = match.end()
            text = ESCAPE.sub(unescape, match.group(1)).split("\0")[0]
            self.read_again(text)
            return [(text, "\0")]
        if self.next() == "'":
            end = self.text.find("'", self.pos + 1)
            if end < 0:
                raise unreadable("a quote is open")
            text = self.text[self.pos + 1:end]
            self.pos = end + 1
            self.read_again(text)
            return [(text, "\0")]
        self.pos += 2 if self.next() == "$" else 1
        pieces, value = [], []
        while self.next() != '"':
            here, char = self.pos, self.next()
            if not char:
                raise unreadable("a quote is open")
            if char == "\\" and self.text[self.pos + 1:self.pos + 2] in ("$", "`", '"', "\\"):
                value.append(self.text[self.pos + 1])
                self.pos += 2
                continue
            if char == "`":
                self.backquote(scope, r"\\([`\\$\n\"])")
            elif char != "$" or not self.dollar(scope):
                value.append(char)
                self.pos += 1
                continue
            pieces += [("".join(value), "\0"), (self.written(here), UNKNOWN)]
            value = []
        self.pos += 1
        return pieces + [("".join(value), "\0")]

    def dollar(self, scope):
        """Read the expansion that starts with $. Return False for a plain $."""
        if self.at("$((") and self.arithmetic(self.pos + 3, scope):
            return True
        if self.at("$("):
            self.parenthesized(scope, False)
            return True
        if self.at("${"):
            self.pos += 2
            if self.next() and self.next() in " \t\n|":
                raise unreadable("${ has a command")
            self.braces(scope)
            return True
        if self.at("$["):
            raise Refusal("parse", "do not use `$[ ]`, an old form of arithmetic. Write `$(( ))`")
        name = PARAMETER.match(self.text, self.pos + 1)
        if not name:
            return False
        self.pos = name.end()
        return True

    def nested(self, scope):
        """Read one quoted text or expansion inside another one. Return False
        when none is here."""
        if self.at_quote():
            self.quoted(scope)
        elif self.next() == "`":
            self.backquote(scope)
        elif self.next() == "\\":
            self.pos += 2
        else:
            return self.next() == "$" and self.dollar(scope)
        return True

    def arithmetic(self, start, scope):
        """Read arithmetic up to its )). Return False, and read nothing, when
        the text is two subshells and not arithmetic."""
        before, commands = (self.text, self.pos, self.joined[:], self.clean), len(self.commands)
        self.pos, depth = start, 0
        while self.pos < len(self.text):
            if self.nested(scope):
                continue
            if self.next() == "(":
                depth += 1
            elif self.next() == ")":
                if depth == 0:
                    if self.at("))"):
                        self.pos += 2
                        self.unsure = True
                        return True
                    break
                depth -= 1
            self.pos += 1
        self.text, self.pos, self.joined, self.clean = before
        del self.commands[commands:]
        return False

    def braces(self, scope):
        start = self.pos
        if PLACE.match(self.text, start):
            self.unsure = True
        while self.next() != "}":
            if not self.next():
                raise unreadable("${ is open")
            if not self.nested(scope):
                self.pos += 1
        if self.splits(start, self.pos + 1):
            self.unsure = True
        self.pos += 1
        self.sets += [(name, text) for name, operator, text in whole_expansion(self.text[start - 2:self.pos]) if operator in ("=", ":=")]

    def backquote(self, scope, escaped=r"\\([`\\$\n])"):
        match = re.compile(r"`((?:\\.|[^\\`])*)`", re.S).match(self.text, self.pos)
        if not match:
            raise unreadable("a backquote is open")
        self.pos = match.end()
        # bash takes each continued line out of backquotes, also in a comment and in quotes.
        text = re.sub(escaped, lambda m: m[1].strip("\n"), match.group(1))
        parser = Parser(text, self.commands, self.scopes, self.texts)
        self.substitution((None,), scope, parser)
        self.others += [parser.text] * (CONTINUED in match.group(1)) + parser.others
        self.sets += parser.sets

    def array(self, scope):
        while True:
            self.skip(newlines=True)
            if self.next() == ")":
                self.pos += 1
                return
            word = self.word(scope)
            if word.bare.startswith("["):
                self.check_index(word)
            if INDEX.match(word.value):
                self.unsure = True

    def loop_head(self, scope):
        """Read the variable of a for or select loop. The list after in is read
        as the arguments of a command called in. The head of an arithmetic for
        is read as an arithmetic command."""
        self.skip()
        if not self.at("(("):
            self.loop = self.word(scope).value

    def pattern(self, scope, regex):
        """Read the word behind =~ or == in [[ ]]. Text in its parentheses is text, also a # or a blank."""
        depth, last = 0, ""
        while self.next() and (depth or self.next() not in " \t\n;&<>)" and (regex or self.next() != "|")):
            if self.nested(scope):
                last = ""
                continue
            last, char = self.next(), last
            if last == "(" and not depth and not regex and char not in ("?", "*", "+", "@", "!"):
                raise unreadable("( is not expected")
            depth += (last == "(") - (last == ")" and depth > 0)
            self.pos += 1

    def condition(self, scope):
        """Read [[ ]], whose operators are not commands or redirections. operand is true when the
        next word is an operand, also when it looks like an operator."""
        operand = True
        while True:
            self.skip(newlines=True)
            if not self.next():
                raise unreadable("[[ is open")
            op = self.operator()
            if op:
                self.pos += len(op)
                operand = True
                continue
            word = self.word(scope)
            keyword = word.keyword()
            if keyword == "]]":
                return
            if word.value in CALCULATES:
                self.unsure = True
            if not operand and keyword in ("=~", "==", "=", "!="):
                self.skip(newlines=True)
                self.pattern(scope, keyword == "=~")
            operand = not operand or bool(UNARY.fullmatch(keyword or ""))

    def case(self, scope):
        self.skip()
        self.word(scope)
        self.skip(newlines=True)
        if self.word(scope).keyword() != "in":
            raise unreadable("case has no in")
        while True:
            self.skip(newlines=True)
            opened = self.next() == "("
            if opened:
                self.pos += 1
            if self.patterns(scope, opened):
                return
            if self.read_list((";;&", ";;", ";&", "esac"), scope) == "esac":
                return

    def patterns(self, scope, opened):
        """Read the patterns of a case clause up to their ). Return True for
        esac, which ends the case when no ( is before it."""
        self.skip()
        if self.word(scope).keyword() == "esac" and not opened:
            return True
        while True:
            self.skip()
            if self.next() == ")":
                self.pos += 1
                return False
            if self.next() != "|":
                raise unreadable("a case pattern has no )")
            self.pos += 1
            self.skip()
            self.word(scope)


def joined_lines(text):
    """Return text with its continued lines joined as the parser joins them. Behind a
    place that the parser cannot read, it starts again in the next line, and a second
    copy of the text has each line joined."""
    found = []
    while CONTINUED in text:
        reader = Parser(text, [], itertools.count(1), {})
        try:
            reader.read_list((None,), ())
            end = len(reader.text)
        except Refusal:
            found.append(text.replace(CONTINUED, ""))
            end = (reader.text + "\n").index("\n", min(reader.pos, len(reader.text)))
        found += reader.others + [reader.text[:end]]
        text = reader.text[end + 1:]
    return "\n".join(found + [text])


def parse(text, texts=None, scope=()):
    """Return the commands of a shell command text in the subshell scope. texts holds
    the variables whose value is known before it."""
    commands = []
    parser = Parser(text, commands, itertools.count(1), dict(texts or {}))
    parser.read_list((None,), scope)
    for command in commands[-1:]:
        command.sets += parser.sets
    set_texts(commands, "\n".join([parser.text] + parser.others), parser.unsure)
    return commands


# Folders.

class Work:
    """done is the number of steps that the given readings of the call took, and given is true
    while the guard judges them."""

    done, given = 0, False


# The parts of a step (see MAX_WORK): a word, a path that a rule judges for the first time, a folder that a glob reads
# and a name in it, a file that a glob gave, a path in a folder that a rule looks up again, also a folder of a path or of
# a new glob and a character of a place that gives a value, a character of a text that a brace or the text of a variable
# gives, a character that a look for the end of a brace, for a bracket or for a name reads, also one of a part of a word
# that can be a path and a value that a new one is compared with, and a look for the folder of a user.
WORD, NEW_PATH, FOLDER, NAME, FILE, PAIR, CHARACTER, LOOK, USER = (
    1 / 64, 1 / 8, 1 / 8, 1 / 256, 1 / 32, 1 / 128, 1 / 500, 1 / 3000, 1 / 2)


def once(rule):
    """Keep the answer of rule for each path. Nothing moves while the guard judges a call, and its readings
    name the same paths again. A new path counts as work."""
    @functools.lru_cache(maxsize=None)
    @functools.wraps(rule)
    def answer(*path):
        Work.done += NEW_PATH
        return rule(*path)

    return answer


# One call names the same folders many times.
@functools.lru_cache(maxsize=None)
def real(path):
    """Return path with no link. Python looks at each folder of path, so each one counts."""
    Work.done += path.count("/") * PAIR
    return os.path.realpath(path) if path else ""


def within(path, folder):
    return bool(folder) and (path == folder or path.startswith(folder.rstrip("/") + "/"))


def temporary_folders():
    return [real(f) for f in ("/tmp", "/private/tmp", os.environ.get("TMPDIR", ""))]


def home():
    return os.path.expanduser("~")


def expand_home(path):
    """Return path with the folder that its first ~ names. The look for the user of a ~name counts."""
    if path[:1] == "~" and path[1:2] not in ("", "/"):
        Work.done += USER
    return os.path.expanduser(path)


@functools.lru_cache(maxsize=None)
def worktree_roots():
    """Return the folder of each worktree of each task in the work root."""
    work = real(WORK)
    if not work:
        return []
    import glob  # Only a destructive command needs it.

    return [real(root) for root in glob.glob(os.path.join(glob.escape(work), "*", "worktrees", "*"))]


def broad(word):
    """Report whether a destructive command must not have word as its path:
    a built path, a relative one, or one that holds much."""
    return word.built or not word.value.startswith("/") or holds_much(real(word.value))


def holds_much(path):
    """Report whether the real path is a folder with the work of many tasks, or
    one above such a folder."""
    held = ["/", real(home()), real(ROOT), real(WORK)] + temporary_folders() + worktree_roots()
    return any(within(folder, path) for folder in held)


def work_parts(path):
    """Return the names of the folders from the work root down to the real
    path, or none when path is not in the work root."""
    if not within(path, real(WORK)):
        return []
    return os.path.relpath(path, real(WORK)).split(os.sep)


@functools.lru_cache(maxsize=None)
def has_brief(task):
    """Report whether the folder task of the work root has a brief for this
    member, or a round file of one."""
    import glob  # Only a removal in a worktree needs it.

    brief = os.path.join(glob.escape(os.path.join(real(WORK), task, "briefs")), "brief-" + glob.escape(MEMBER))
    return bool(glob.glob(brief + ".md") or glob.glob(brief + "-fix-*.md"))


# The ID of a task, as internal/taskclean reads it. The folder of a run of the
# team has run- after its date.
TASK_ID = re.compile(r"\d{4}-\d{2}-\d{2}-(?!run-)[a-z0-9-]+")


def coordinator_place(parts):
    """Report whether a coordinator can remove the entry at parts, the names
    below the work root: a task folder and what is in it, but no worktree and no
    folder that holds one."""
    if not TASK_ID.fullmatch(parts[0]):
        return False
    if len(parts) > 1 and parts[1] != "worktrees":
        return True
    task = os.path.join(real(WORK), parts[0])
    return len(parts) < 3 and not any(within(root, task) for root in worktree_roots())


def in_temporary(path):
    """Report whether the real path is below a temporary folder. A TMPDIR that
    holds the home folder is none."""
    *fixed, chosen = temporary_folders()
    folders = fixed + [chosen] * (not within(real(home()), chosen))
    return any(path != folder and within(path, folder) for folder in folders)


def own_worktree(folder):
    """Report whether folder is in a worktree of a task with a brief for this
    member."""
    parts = work_parts(real(folder))
    return len(parts) > 2 and parts[1] == "worktrees" and has_brief(parts[0])


def throwaway(folder):
    """Report whether the repository of folder shares nothing with the project:
    the folder and its shared git folder are below a temporary folder, and not in
    the work root or the project."""
    shared = common_dir(folder)
    return bool(shared) and all(in_temporary(path) and not within(path, real(WORK)) and not within(path, real(ROOT))
                                for path in (real(folder), shared))


@once
def own_place(path):
    """Report whether this member can remove the entry at the real path. The work
    root and the project decide first, because they can be below a temporary
    folder."""
    parts = work_parts(path)
    if parts:
        if len(parts) > 3 and parts[1] == "worktrees":
            return parts[3] != ".git" and has_brief(parts[0])
        return (parts[1:2] == ["outputs"] and parts[2:3] in (["probes-" + MEMBER], ["data-" + MEMBER])
                or GIT_CLASS == COORDINATOR and coordinator_place(parts))
    if within(path, real(ROOT)):
        below = os.path.relpath(path, real(ROOT)).split(os.sep)[0]
        return not GIT_CLASS and below not in (".", ".git")
    return in_temporary(path)


def folder_allows(cwd):
    """Report whether a member with a git class can use git in cwd."""
    path = real(cwd)
    if not os.path.isdir(path):
        return False
    parts = work_parts(path)
    if parts:
        return len(parts) > 2 and parts[1] == "worktrees" or parts[1:3] == ["outputs", "probes-" + MEMBER]
    if within(path, real(ROOT)):
        return GIT_CLASS == COORDINATOR
    return any(within(path, folder) for folder in temporary_folders())


def repository_top(folder):
    """Return the top folder of the repository or the worktree that holds folder,
    or None when folder is in no repository."""
    path = real(folder)
    while not os.path.exists(os.path.join(path, ".git")):
        if path == os.path.dirname(path):
            return None
        path = os.path.dirname(path)
    return path


def common_dir(folder):
    """Return the git folder that the repository of folder shares with its
    worktrees, or None when folder is in no repository."""
    top = repository_top(folder)
    if top is None:
        return None
    dot = os.path.join(top, ".git")
    if os.path.isdir(dot):
        return real(dot)
    with open(dot, encoding="utf-8") as file:
        git_dir = os.path.join(top, file.read().partition("gitdir:")[2].strip())
    try:
        with open(os.path.join(git_dir, "commondir"), encoding="utf-8") as file:
            return real(os.path.join(git_dir, file.read().strip()))
    except OSError:
        return real(git_dir)


def user_git_files():
    return [real(os.path.join(home(), name)) for name in (".gitconfig", ".config/git")]


def is_git_setting(path, users):
    """Report whether path is the git config of the user, which users names, or
    the config or a hook of a repository."""
    _, git, below = path.partition("/.git/")
    return (any(within(path, user) for user in users)
            or bool(git) and (os.path.basename(below) in ("config", "config.worktree") or "hooks" in below.split("/")))


def limit_folders():
    """Return the folders where no member changes a file: the session folder, the
    Claude configs of this process, and those of all sessions of the team."""
    folders = [SESSION_DIR] + [os.path.join(START, os.environ[v]) for v in CONFIGS if os.environ.get(v)]
    return [real(folder) for folder in folders + [os.path.join(STATE, "claude")] * bool(STATE)]


@once
def protected(path):
    """Report whether no member can change the file at the absolute path."""
    path = real(path)
    if any(within(path, folder) for folder in limit_folders()):
        return True
    if is_git_setting(path, user_git_files()):
        return True
    folder, name = os.path.split(path)
    if os.path.basename(folder) == ".claude" and name in ("settings.json", "settings.local.json"):
        project = os.path.dirname(folder)
        parts = work_parts(project)
        return project == real(ROOT) or len(parts) == 3 and parts[1] == "worktrees"
    logs = fnmatch.fnmatchcase(name, "refusals-*.log") or fnmatch.fnmatchcase(name, "cd-*.json")
    return folder == real(STATE) and logs


@once
def holds_protected(path):
    """Report whether the entry at the real path is a protected file, or a folder
    that holds one."""
    if protected(path):
        return True
    folder = path if os.path.basename(path) == ".claude" else os.path.join(path, ".claude")
    settings = [os.path.join(folder, name) for name in ("settings.json", "settings.local.json")]
    known = [STATE] + user_git_files() + [f for f in settings if os.path.lexists(f) and protected(f)]
    return any(within(folder, path) for folder in limit_folders() + [real(f) for f in known])


def absolute(word, cwd):
    """Return the path that word names for bash in the folder cwd."""
    path = word.value
    if word.bare.startswith("~"):
        path = expand_home(path)
    return os.path.join(cwd, path)


def writes_file(op, target):
    """Report whether a redirection of this operator and target writes a file,
    and does not copy a descriptor."""
    return op in WRITES and not (op == ">&" and re.fullmatch(r"\d*-?", target.value))


def check_write(words, folders):
    """Refuse a redirection or tee into words that writes a protected file from one of folders."""
    if any(protected(absolute(word, folder)) for word in words if not word.open for folder in folders):
        refuse_protected()


# The programs that write the files that their operands name, with the short
# options and the long options that take a value.
FILE_WRITERS = {
    "cp": ("tS", ("target-directory", "suffix", "sparse", "no-preserve")),
    "mv": ("tS", ("target-directory", "suffix")),
    "ln": ("tS", ("target-directory", "suffix")),
    "install": ("tSgmo", ("target-directory", "suffix", "group", "mode", "owner", "strip-program")),
    "truncate": ("sr", ("size", "reference")),
}


def copies(name, args):
    """Yield, for each reading of the options of a program of FILE_WRITERS or of
    rsync, whether an option names its folder, whether its destination is no
    folder to copy into, the words of its destinations, and the words of its
    sources. An option that no table lists is read both ways (see sweep)."""
    for short, long, operands, values in option_readings(args, *(FILE_WRITERS.get(name) or READERS[name])):
        target = values_of(values, "t", "target-directory")[:1]
        exact = name != "rsync" and has(short, long, "T", "no-target-directory")
        if name == "truncate":
            yield False, exact, operands, []
        elif target and name != "rsync":
            yield True, exact, target, operands
        else:
            yield False, exact, operands[-1:], operands[:-1]


def check_file_writer(name, args, folders):
    """Refuse a cp, mv, ln, install or truncate that writes a protected file from
    one of folders: its destination, a file that it makes in a destination folder,
    or a file of truncate."""
    for into, _, destinations, sources in copies(name, args):
        for word, cwd in itertools.product([w for w in destinations if not w.open], folders):
            path = absolute(word, cwd)
            folder = into or word.value.endswith("/") or os.path.isdir(path)
            made = [os.path.join(path, os.path.basename(s.value.rstrip("/"))) for s in sources if folder and not s.open]
            if any(protected(p) for p in [path] + made):
                refuse_protected()


def refuse_protected():
    raise Refusal("protected", "this file holds a limit of the team, and no member changes it. "
                  "Ask the lead for the change that you need")


# The texts of a word.

# The variables whose value the guard reads from its own environment. A text
# that it cannot know is UNKNOWN in a pattern.
CONFIGS = ("CLAUDE_CONFIG_DIR", "AGENT_TEAM_USER_CLAUDE_DIR")
KNOWN = ("HOME",) + CONFIGS
UNKNOWN = "\1"
VARIABLE = re.compile(r"\$(\{)?(\w+)(?(1)\})")
# An expansion with a text that it can give, such as ${x:-text}.
DEFAULT = re.compile(r"\$\{\w+(?:\[[^\]]*\])?:?[-=+](.+)\}", re.S)
GLOB = re.compile(r"[*?\[]")
QUOTED_GLOB = re.compile(r"\[([*?\[])\]")
# A bracket expression of a glob, and one that Python reads as bash does.
BRACKET = re.compile(r"\[[!^]?\]?(?:\[([:.=])[^/]*?\1\]|[^\]/])*\]")
SIMPLE_BRACKET = re.compile(r"\[!?\w(?:[\w.]|-(?=\w))*\]", re.A)
MAX_WORDS = 1000
MAX_STEPS = 1000000
# The most characters of a path that the system opens (PATH_MAX of Linux).
MAX_PATH = 4096


def literal(text):
    """Return the glob pattern that names only text."""
    return GLOB.sub(r"[\g<0>]", text)


def unquoted(pattern):
    """Return the text that pattern names when each glob character is quoted."""
    return QUOTED_GLOB.sub(r"\1", pattern)


def has_glob(pattern):
    """Report whether pattern has a glob character that is not quoted."""
    return bool(GLOB.search(QUOTED_GLOB.sub("", pattern)))


def files(pattern):
    """Return the files that the glob pattern names. A pattern with no glob
    character, or only quoted ones, names itself: a look at the folder for each
    word of a long quoted text can take longer than the time limit."""
    if not has_glob(pattern):
        return [unquoted(pattern)]
    found = glob_files(pattern)
    Work.done += len(found) * FILE
    return found


@functools.lru_cache(maxsize=None)
def names_in(folder):
    """Return the number of names in folder."""
    try:
        return len(os.listdir(folder))
    except OSError:
        return 0


@functools.lru_cache(maxsize=None)
def glob_files(pattern):
    """Return the files that the glob pattern names. In a given reading, it counts each folder that the glob
    reads, with its names: a glob that names no file can read many. Python looks for the ] of each [ up to the end, and at
    each folder of the pattern."""
    import glob  # Only a pattern needs it.

    if Work.given:
        Work.done += pattern.count("[") * len(pattern) * LOOK + pattern.count("/") * PAIR
        folder, name = os.path.split(pattern)
        for path in files(folder):
            Work.done += FOLDER + (names_in(path) * NAME if has_glob(name) else 0)
    return glob.glob(pattern)


def expanded(text, texts):
    """Return the text that the expansion text gives: the value of a variable of
    KNOWN or of texts, and UNKNOWN for each other expansion."""
    match = VARIABLE.fullmatch(text)
    name = match and match[2]
    return (os.environ.get(name) if name in KNOWN else texts.get(name)) or UNKNOWN


# One text stands in many readings of a call.
@functools.lru_cache(maxsize=None)
def read_parts(text):
    """Return the parts of the text behind the operator of an expansion, and the places in
    them of each expansion outside quotes, as in a Word, or None when the guard cannot read it."""
    reader, parts, splits = Parser(text, [], itertools.count(1), {}), [], []
    try:
        while char := reader.next():
            if char in WORD_END:
                # Such a character ends no word in an expansion.
                parts.append((char, char))
                reader.pos += 1
            else:
                word = reader.word(())
                splits += [len(parts) + at for at in word.splits]
                parts += word.parts
    except Refusal:
        return None
    return parts, splits


def default_parts(text):
    """Return the parts of the text that an expansion such as ${x:-text} gives, or
    None when it gives none that the guard can read."""
    match = DEFAULT.fullmatch(text)
    read = match and read_parts(match[1])
    return read[0] if read else None


def characters(parts, texts, defaults):
    """Return the characters of the parts of a word, each with whether it is
    unquoted. With defaults, an expansion gives its default_parts."""
    chars = []
    for text, kind in parts:
        default = default_parts(text) if defaults and kind == UNKNOWN else None
        if default is not None:
            chars += characters(default, texts, True)
            continue
        if kind == UNKNOWN:
            # The text can be long, because the texts of other variables are in it.
            text = expanded(text, texts)
            Work.done += len(text) * CHARACTER
        chars += [(char, kind not in ("\0", UNKNOWN)) for char in text]
    return chars


def first_brace(chars):
    """Return the places of the first { of chars that starts a brace expansion, of its commas, and of its }, or None. As
    in bash, a } before a comma or a .. does not close it, a { with no such } is text, and so is {} at the start."""
    steps = 0
    for start in [at for at, char in enumerate(chars) if char == ("{", True)]:
        if start == 0 and chars[1:2] == [("}", True)]:
            continue
        depth, commas, dots = 0, [], False
        for at in range(start + 1, len(chars)):
            char, plain = chars[at]
            if not plain:
                continue
            if char == "}" and depth == 0 and (commas or dots):
                return start, commas, at
            depth += (char == "{") - (char == "}" and depth > 0)
            if depth == 0 and char == ",":
                commas.append(at)
            if depth == 0 and char == "." and chars[at + 1:at + 2] == [(".", True)]:
                dots = dots or chars[at + 2:at + 3] != [("}", True)]
        steps += len(chars) - start
        Work.done += (len(chars) - start) * LOOK
        if steps > MAX_STEPS:
            raise unreadable("it has too many open braces")
    return None


def brace_words(chars):
    """Return the words that the braces of chars give. chars holds pairs of a
    character and whether it is unquoted."""
    found = first_brace(chars)
    if found is None:
        return [chars]
    start, commas, end = found
    middles = [[(UNKNOWN, False)]]
    if commas:
        ends = [start] + commas + [end]
        middles = [w for a, b in zip(ends, ends[1:]) for w in brace_words(chars[a + 1:b])]
    tails = brace_words(chars[end + 1:])
    if len(middles) * len(tails) > MAX_WORDS:
        raise unreadable("its braces give too many words")
    words = [chars[:start] + middle + tail for middle in middles for tail in tails]
    Work.done += sum(map(len, words)) * CHARACTER
    return words


def glob_pattern(tokens):
    """Return the glob pattern of tokens, pairs as in brace_words: a quoted glob
    character is in brackets, and so is a [ that starts no bracket expression. A
    bracket expression that Python does not read as bash does is UNKNOWN. BRACKET
    looks for the end of each class, such as [:alpha:], up to the end."""
    plain = "".join(char if unquoted else "\0" for char, unquoted in tokens)
    Work.done += sum(map(plain.count, ("[:", "[.", "[="))) * len(plain) * LOOK
    found, at = [], 0
    while at < len(tokens):
        # A bracket expression ends in its part of the path. The look for its end keeps a long text fast.
        ends = plain[at] == "[" and "]" in plain[at:at + MAX_PATH].partition("/")[0]
        bracket = BRACKET.match(plain, at) if ends else None
        if bracket:
            found.append(bracket[0] if SIMPLE_BRACKET.fullmatch(bracket[0]) else UNKNOWN)
            at = bracket.end()
            continue
        char, unquoted = tokens[at]
        found.append(char if unquoted and char != "[" else literal(char))
        at += 1
    return "".join(found)


def home_path(text):
    """Return text with the folder that its first ~ names, or UNKNOWN when only
    bash knows it, such as ~+."""
    path = expand_home(text)
    return UNKNOWN + text[len(text.split("/")[0]):] if path.startswith("~") else path


def patterns(word):
    """Return the texts that word gives, each as a glob pattern (see
    glob_pattern)."""
    has_default = any(kind == UNKNOWN and DEFAULT.fullmatch(text) for text, kind in word.parts)
    found = []
    for defaults in (False, True) if has_default else (False,):
        for tokens in brace_words(characters(word.parts, word.texts, defaults)):
            text = glob_pattern(tokens)
            found.append(home_path(text) if tokens[:1] == [("~", True)] else text)
    return found


def split_patterns(word):
    """Return the patterns of word, and each part of one with a blank when bash
    splits it. split_words does not split the default text of an expansion, because
    the variable can have a value."""
    texts = patterns(word)
    return texts + [part for text in texts if word.splits for part in text.split()]


# mktemp with no argument but -d, -q and one fixed template with an absolute path.
MADE = "mktemp-new"
MKTEMP = re.compile(r"\"?\$\(mktemp(?: -[dq]+)*(?: (['\"]?)(/[^'\"\s$`*?\[{~()]+)\1)?\)\"?")


def set_texts(commands, text, unsure):
    """Fill the texts of the words of commands: the value of each variable that
    the call sets as name=value to a known text, and names no other time. The
    result of mktemp is a made-up new path in the folder where it makes one.
    With unsure, text can change a variable that it does not name."""
    found_at = {}
    assigned = [(n, w) for n, command in enumerate(commands) for w in command.assigned]
    # The guard reads a text that git runs again in each given reading, and looks for each name in the whole text.
    Work.done += len(assigned) * len(text) * LOOK
    for number, word in assigned:
        name, equals, _ = word.value.partition("=")
        value = option_word(word, len(name) + 1)
        made = MKTEMP.fullmatch(value.value)
        found = [os.path.join(os.path.dirname(made[2] or "/tmp/"), MADE)] if made else patterns(value)
        # The letter of an option, as in stat -c, is no use of the variable c.
        mentions = re.findall(r"(?<![\w${])(?<!\s-)%s(?!\w)|(?<!\$)\{%s\}(?=[<>])" % (re.escape(name), re.escape(name)), text)
        if len(mentions) == 1 and len(found) == 1 and not GLOB.search(found[0]):
            word.texts[name] = found[0]
            found_at[name] = number, value, bool(made)
    if not unsure and not re.search(r"(?<!\w)IFS(?!\w)", text):
        mark_known(commands, found_at)
    globs = unsure or bool(GLOB_SETTINGS.search(text))
    for command in commands:
        command.globs = globs
        command.words = command.words[:1] + [part for word in command.words[1:] for part in split_words(word)]


# An expansion of the whole value of a variable. The third group is there when an
# empty value stops the command.
WHOLE_VALUE = re.compile(r"\$(?:(\w+)|\{(\w+)(:\?.*)?\})", re.S)
USED = re.compile(r"\$\{?(\w+)")
# The variables that bash sets by itself (TestGuardShellVariables).
SHELL_VARIABLES = re.compile("BASH.*|COMP_.*|EPOCH.*|OPT(ARG|ERR|IND)|S?RANDOM|(OLD)?PWD|E?UID|PPID|_|COPROC|DIRSTACK|FUNCNAME|GROUPS|"
                             "HISTCMD|LINENO|MAPFILE|PIPESTATUS|REPLY|SECONDS|SHELLOPTS|SHLVL")


# The builtins of bash that can change a variable that their words name, and the ones that run a text or a file, that
# calculate, or that load a builtin (TestGuardBuiltinsAgreeWithBash).
NAMERS = SETTERS + ("[", "getopts", "mapfile", "printf", "read", "readarray", "test", "wait")
RUNNERS = (".", "source", "alias", "bind", "compgen", "enable", "eval", "fc", "let", "trap")


def changing_words(commands):
    """Return the text of each word that can name a variable that a builtin changes,
    or None when a builtin can change a variable that the call does not show."""
    found = []
    for words in [words for command in commands for words, _ in unwrap(command.words) if words]:
        name, args = name_of(words[0]), words[1:]
        if name == "trap" and len(args) > 1 and all(w.value in ("EXIT", "0") for w in args[1:]):
            continue  # It runs when each other command is done.
        if name in RUNNERS:
            return None
        if name == "printf":
            at = 0
            while at < len(args) and args[at].value.startswith("-v"):
                at += 1 if len(args[at].value) > 2 else 2
            at += [w.value for w in args[at:at + 1]] == ["--"]
            if any(w.built or re.search(r"%[^%a-zA-Z]*[hlLjzt]*n", w.value) for w in args[at:at + 1]):
                return None
            args = args[:at]
        if name not in NAMERS or name in ("test", "[") and not tests_name(args):
            continue
        # The callback of mapfile runs, and declare -i and -n make a later assignment calculate or set
        # another variable.
        lasts = "-\\w*C" if name in ("mapfile", "readarray") else "-\\w*[in]" if name in SETTERS else "(?!)"
        if any(w.built or "[" in w.value or re.match(lasts, w.value) for w in args):
            return None
        found += [w.value for w in args]
    return found


def tests_name(args):
    """Report whether args of test can have the operator -v, also from a variable.
    One with no quotes can give more than one word."""
    return any(w.value == "-v" or w.splits for w in args) or any(
        word.built and not re.match(r"[-=!<>\])]", after.value) for word, after in zip(args, args[1:]))


def joins_name(word):
    """Report whether a brace of word adds to the name of a variable: bash expands
    braces first, so $D{a,b} is $Da and $Db, and {$,x}D is $D and xD. A quoted part
    follows each expansion in quotes, so its name ends there."""
    for found in brace_words([(text, kind not in ("\0", UNKNOWN)) for text, kind in word.parts]):
        for (text, plain), (after, after_plain) in zip(found, found[1:]):
            longer = after == UNKNOWN or after_plain and re.match(r"\w", after)
            if plain and text == "$" or longer and re.fullmatch(r"\$\w+", text):
                return True
    return False


def mark_known(commands, found_at):
    """Set known for each word of commands. found_at has the place and the value of
    each assignment of a variable with one, and whether it is the result of mktemp.
    A name counts when its command does only that and bash surely runs it, its
    value is a known text that is not empty, and nothing can change it."""
    if not found_at:
        return
    changing, known = changing_words(commands), {}

    def changes(name):
        # A word such as -aD has the name behind the letter of an option.
        named = r"(?<![\w-])%s(?!\w)|^-\w*[apvV]%s$" % (re.escape(name), re.escape(name))
        return any(re.search(named, value) for value in changing)

    if changing is None or changes("IFS"):
        return

    def is_known(word, number):
        for at, (part, kind) in enumerate(word.parts):
            if kind != UNKNOWN:
                continue
            match = WHOLE_VALUE.fullmatch(part)
            if not match or (match[1] or match[2]) not in known:
                return False
            set_by, made, blank = known[match[1] or match[2]]
            around = commands[set_by].lists
            if set_by >= number or commands[number].lists[:len(around)] != around:
                return False
            # mktemp can fail, and its folder can have a blank.
            if made and not match[3] or blank and at in word.splits:
                return False
        return True

    for name, (number, value, made) in found_at.items():
        command = commands[number]
        if name in KNOWN or SHELL_VARIABLES.fullmatch(name) or changes(name):
            continue
        if not command.sure or command.words or command.redirects:
            continue
        if made:
            known[name] = number, True, True
        elif value.value and not value.bare.startswith("~") and is_known(value, number):
            value.known = True
            known[name] = number, False, any(known[used][2] for used in USED.findall(value.value) if used in known)
            # The value as set_texts read it has no text for ${x:?}.
            value.texts[name] = patterns(unguarded(value))[0]
    for number, command in enumerate(commands):
        for word in command.words:
            word.known = is_known(word, number)


def split_words(word):
    """Return the words that bash makes of word with its texts: it splits the known value of
    a variable outside quotes at each blank. Each one stays built, because a variable gave it.
    In a given reading, give splits the words that get a value, and this one the others."""
    values = {at: expanded(word.parts[at][0], word.texts) for at in word.splits}
    if not any(re.search(r"\s", value) for value in values.values()):
        return [word]
    found = [[]]
    for at, part in enumerate(word.parts):
        if at not in values or UNKNOWN == values[at]:
            found[-1].append(part)
            continue
        for number, piece in enumerate(re.split(r"\s+", values[at])):
            if number:
                found.append([])
            found[-1] += [(char, char if char == UNKNOWN else "\0") for char in piece]
    words = [Word("".join(text for text, _ in parts), "".join(kind for _, kind in parts).replace(UNKNOWN, "\0"), True,
                  word.quoted, parts, word.texts) for parts in found if parts]
    for part in words:
        part.known, part.whole = word.known, word
    return words


def named_paths(word):
    """Return the patterns of the paths that word can give a program: the whole
    word, and the part after an option letter or after one of = @ < , and :,
    also in a file: address. A text of more than MAX_PATH characters is no path:
    each part of a long text would take time that grows with its square. The
    characters of the parts count."""
    found = set()
    for text in split_patterns(word):
        found.add(text)
        if text.startswith("-"):
            found |= {expand_home(text[2:]), text[text.find("/"):]}
        for match in re.finditer("[=@<,:]", text):
            Work.done += min(len(text) - match.end(), MAX_PATH) * LOOK
            found.add(expand_home(re.sub(r"^//[^/]*(?=/)", "", text[match.end():])))
    return {text for text in found if 0 < len(text) <= MAX_PATH}


# A part of a path that is only UNKNOWN: a folder or a file with any name.
ANY_NAME = re.compile("(?:^|/)%s+(?=/|$)" % UNKNOWN)


# The most folders that the options of a command can name.
MAX_FOLDERS = 64


def path_below(folder, text):
    """Return the pattern text in folder. A text with an unknown start can be an
    absolute path, so the folder does not count for it."""
    return text if text.startswith(UNKNOWN) else os.path.join(folder, text)


def folder_options(words):
    """Yield the place of each option -C, --chdir and --directory in words, and a list
    with its value: a part of the word, the next word, or nothing."""
    for at, word in enumerate(words):
        name, equals, _ = word.value.partition("=")
        if long_option(name, "chdir", "directory"):
            given = len(name) + 1 if equals else 0
        elif re.match("-[A-Za-z]*C", name):
            given = name.index("C") + 1
        else:
            continue
        yield at, [option_word(word, given)] if given and word.value[given:] else words[at + 1:at + 2]


def option_folders(words, folders):
    """Return the folders that the options -C, --chdir and --directory of words
    name, in their order. Each one starts at each of folders and at the one
    before it. More than MAX_FOLDERS are refused: each rule looks at each word in
    each folder."""
    found = []
    for _, values in folder_options(words):
        for value in values:
            found += [path_below(folder, text) for folder in folders + found[-1:] for text in patterns(value)]
        if len(found) > MAX_FOLDERS:
            raise unreadable("its options name too many folders")
    return found


def paths_in(folder, words):
    """Return the patterns of the paths that words name in folder."""
    return [os.path.join(folder, text) for word in words for text in patterns(word)]


def last_folder(words, folder):
    """Return the folder where a program runs behind words, in folder."""
    return ([folder] + option_folders(words, [folder]))[-1]


# Reads of secrets.

LOGIN = ".credentials.json"
# The programs that read no file that a word of their command names.
NO_READERS = ("echo", "printf", "ls", "stat", "test", "[")
SEARCHES = ("grep", "egrep", "fgrep", "rg")
# The options of ps that take a value: the letters with a dash and without one,
# and the long options.
PS_VALUES = {True: "oOpCgGstuUqk", False: "oOpqtUk"}
PS_NAMES = ("--format", "--pid", "--ppid", "--sort", "--user", "--User", "--group", "--Group", "--tty", "--sid",
            "--cols", "--columns", "--width", "--rows", "--lines")


def secret_refusal():
    return Refusal("secret-read", "no member reads the environment of a process or a login file. For the name or the "
                   "arguments of a process, use ps or /proc/<pid>/cmdline. To see your own variables, use env. To "
                   "search in the transcripts, give the folder projects/")


def is_environ(path):
    """Report whether the absolute pattern path can name the environment of a
    process or of a thread."""
    parts = os.path.normpath(path).lstrip("/").split("/")
    return (path.startswith("/") and len(parts) in (3, 5) and parts[0] == "proc"
            and fnmatch.fnmatchcase("environ", parts[-1]) and (len(parts) == 3 or fnmatch.fnmatchcase("task", parts[2])))


def is_secret(path):
    """Report whether the absolute path names a secret, also through a link."""
    target = real(path)
    return is_environ(path) or is_environ(target) or os.path.basename(target) == LOGIN and os.path.exists(target)


@once
def can_be_secret(path):
    """Report whether the pattern path can name a secret. In a folder that the
    guard does not know, the name decides, when it does not start with a text
    that the guard does not know."""
    folder, name = os.path.split(path)
    path = path.replace(UNKNOWN, "*")
    if is_environ(path):
        return True
    if ANY_NAME.search(folder):
        name = name.replace(UNKNOWN, "*")
        return name[:1] not in ("*", "?") and any(fnmatch.fnmatchcase(secret, name) for secret in ("environ", LOGIN))
    return not ANY_NAME.search(name) and any(is_secret(file) for file in files(path))


@once
def holds_secret(path):
    """Report whether a folder that the pattern path names holds a secret, at
    any depth."""
    if ANY_NAME.search(path):
        name = os.path.basename(path.rstrip("/.")).replace(UNKNOWN, "*")
        return name.startswith(".") and fnmatch.fnmatchcase(".claude", name) or path.startswith("/proc/")
    configs = [os.path.join(home(), ".claude")] + [os.path.join(START, os.environ.get(v) or "") for v in CONFIGS]
    logins = [real(os.path.join(f, LOGIN)) for f in configs]
    for path in files(path.replace(UNKNOWN, "*")):
        path = real(path)
        if (within("/proc", path) or re.fullmatch(r"/proc/(\d+|self|thread-self)(/task(/\d+)?)?", path)
                or any(within(login, path) and os.path.exists(login)
                       for login in logins + [real(os.path.join(path, LOGIN))])):
            return True
    return False


def ps_prints_environ(args):
    """Report whether ps gets an e in a group of options with no dash, or the
    option -E of macOS."""
    values, at = [w.value for w in args], 0
    while at < len(values):
        value, at = values[at], at + 1
        if value.startswith("--"):
            at += value in PS_NAMES
            continue
        dash = value.startswith("-")
        letters = re.match("[A-Za-z]*", value.lstrip("-"))[0]
        for place, letter in enumerate(letters, 1):
            if letter == ("E" if dash else "e"):
                return True
            if letter in PS_VALUES[dash]:
                at += place == len(letters)
                break
    return False


def search_words(name, args):
    """Return the files that a grep or rg reads for its patterns, the files and
    folders that it searches, and whether it reads each file below a folder."""
    short, long, other, values = read_options(
        args, "efmABCdD", ("regexp", "file", "include", "exclude", "exclude-dir", "directories"), {})[0]
    if not has(short, long, "e", "regexp", "file") and "f" not in short:
        other = other[1:]
    files = values_of(values, "f", "file")
    recursive = any(w.built or "recurse".startswith(w.value) for w in values_of(values, "d", "directories"))
    return files, other, (recursive or name == "rg" or "R" in short
                          or has(short, long, "r", "recursive", "dereference-recursive"))


def check_secret_read(name, args, folders):
    """Refuse a program that reads a secret, for a shell in one of folders."""
    if name == "ps" and ps_prints_environ(args):
        raise secret_refusal()
    if name in NO_READERS or name == "git" and not any(w.value == "--no-index" for w in args):
        return
    if name in SEARCHES:
        files, searched, recursive = search_words(name, args)
        args = files + searched
        if recursive:
            check_secret_folders(searched, folders)
    check_secret_words(args, folders)


def any_path(rule, words, folders, read=named_paths):
    """Report whether rule holds for a path that words name in one of folders. read gives the paths of a word."""
    texts = {text for word in words for text in read(word)}
    Work.done += len(texts) * len(folders) * PAIR
    return any(rule(os.path.join(folder, text)) for text in texts for folder in folders)


def check_secret_words(words, folders):
    if any_path(can_be_secret, words, folders):
        raise secret_refusal()


def check_secret_folders(words, folders):
    """Refuse a read of each file below the folders that words name. No word is
    the folder of the shell."""
    if any_path(holds_secret, words or [plain_word(".")], folders, split_patterns):
        raise secret_refusal()


def finds_secret(tests):
    """Report whether the tests of a find can match the name of a secret. A
    test with an operator other than and can match each name."""
    values = [w.value for w in tests]
    names = [w for before, w in zip(values, tests[1:]) if before in ("-name", "-iname")]
    return (not names or bool({"-o", "-or", ",", "!", "-not"} & set(values))
            or any(w.built or fnmatch.fnmatch(secret, w.value.lower()) for w in names for secret in ("environ", LOGIN)))


# Writes of the git config, and of the hooks.

CONFIG_READS = ("get", "get-all", "get-regexp", "get-urlmatch", "get-color", "get-colorbool", "list")
CONFIG_WRITES = ("add", "replace-all", "unset", "unset-all", "rename-section", "remove-section", "edit")
# The options of git config that take a value, and those that take none.
CONFIG_VALUES = ("file", "blob", "type", "default", "comment", "value", "url")
CONFIG_FLAGS = ("lez", CONFIG_READS + CONFIG_WRITES + (
    "global", "system", "local", "worktree", "show-origin", "show-scope", "show-names", "name-only", "null",
    "includes", "no-includes", "all", "regexp", "fixed-value", "no-type", "bool", "int", "path", "expiry-date",
    "bool-or-int", "bool-or-str"))
REMOTE_WRITES = ("add", "set-url", "rename", "remove", "rm", "set-branches")


def config_reads(short, long, words):
    """Report whether a reading of the arguments of git config only reads."""
    if "e" in short or any(long_option(v, *CONFIG_WRITES) and not long_option(v, *CONFIG_READS) for v in long):
        return False
    if "l" in short or any(long_option(v, *CONFIG_READS) for v in long) or words[:1] in (["get"], ["list"]):
        return True
    return not words or len(words) == 1 and "." in words[0]


def writes_config(name, args):
    """Report whether git config or git remote writes a config."""
    if name == "config":
        return not all(config_reads(short, long, [w.value for w in other])
                       for short, long, other, _ in option_readings(args, "f", CONFIG_VALUES, CONFIG_FLAGS))
    if name == "remote":
        words = [w for w in args if not w.value.startswith("-")]
        return bool(words) and (words[0].built or words[0].value in REMOTE_WRITES)
    return False


# The session environment.

# The devices that keep nothing. Each other path is a file: /dev/shm holds files.
DEVICE = re.compile(r"/dev/(null|zero|full|tty|stdout|stderr|fd/[012])")
# The arguments with which a command prints each variable of the session, but for
# declare and typeset (see dumps_environment). The test runs each builtin of bash with
# each option.
DUMPS = {
    "set": re.compile("(?!)"),
    "printenv": re.compile("-0+|--(n(u(ll?)?)?)?"),
    "export": re.compile("-[np]+|--"),
}
# The programs that get a dump in a pipe and write no file, next to ONLY_READ and
# sort with no -o.
PIPE_READS = ("column", "fold", "rev", "cksum", "fmt", "expand")


def dumps_environment(command, words, wrappers):
    """Report whether command prints each variable of the session, with words as
    its program behind wrappers. An option of env that the guard does not know
    counts as one that keeps the variables."""
    if not words:
        ignores = any(w.value == "-" or re.match("-[0v]*i", w.value) or long_option(w.value, "ignore-environment")
                      for w in command.words)
        return "env" in wrappers and not ignores
    name, args = name_of(words[0]), [w.value for w in words[1:]]
    if name in ("declare", "typeset"):
        # An option with + picks no variable. One with - picks those with its attribute, and -x those of the session.
        given = "".join(arg[1:] for arg in args if arg[:1] == "-" and arg != "--")
        return all(re.fullmatch("[-+][aAcfFgGiIlnprtux]+|--", arg) for arg in args) and not set("fF") & set(given) and (
            "x" in given or not set("aAcilnrtu") & set(given))
    prints = DUMPS.get(name)
    return bool(prints) and all(prints.fullmatch(arg) for arg in args)


# A command can read a pipe with many commands on its other side.
@functools.lru_cache(maxsize=None)
def writes_input(command):
    """Report whether a command that gets a dump can write it into a file."""
    for words, _ in unwrap(command.words):
        name = name_of(words[0]) if words else ""
        if name == "sort":
            short, long, _ = options_of(words[1:], "kStT")
            if has(short, long, "o", "output"):
                return True
        elif words and name not in ONLY_READ + PIPE_READS:
            return True
    return False


def filed_commands(commands):
    """Return the IDs of the commands whose output can reach a file: with a
    redirection, after an exec that sends the output of its shell into one,
    through a command that reads it, or through descriptor 0 or 2 when a command
    of the call sends one of the two into a file."""
    found, shells = set(), set()
    strays = any(command.strays for command in commands)
    for command in commands:
        if [w.value for w in command.words] == ["exec"] and command.filed:
            shells.add(command.scope)
        if command.filed or command.lent and strays or any(command.scope[:n] in shells for n in range(len(command.scope) + 1)):
            found.add(id(command))
    for command in reversed(commands):
        if any(id(reader) in found or writes_input(reader) for reader in command.readers):
            found.add(id(command))
    return found


@once
def is_repository(path):
    """Report whether the pattern path names a repository that exists: a folder
    with a .git, a bare repository, or a .git."""
    return any(map(repository_at, files(path)))


def git_folder_at(file):
    """Report whether file is a .git or a bare repository."""
    return os.path.isfile(os.path.join(file, "HEAD")) or os.path.basename(file) == ".git" and os.path.lexists(file)


def in_git_folder(file):
    while os.path.dirname(file) != file:
        file = os.path.dirname(file)
        if git_folder_at(file):
            return True
    return False


def repository_at(file):
    return os.path.lexists(os.path.join(file, ".git")) or git_folder_at(file)


def init_paths(options, args, folder):
    """Return the patterns of the folder of a git init that starts in folder, and
    of the git folders that its options name."""
    values = read_options(options, "Cc", ("git-dir", "work-tree", "namespace", "config-env"), {})[0][3]
    words, found = values_of(values, "", "git-dir"), []
    for _, _, other, values in option_readings(
            args, "b", ("initial-branch", "template", "separate-git-dir", "object-format", "ref-format"),
            ("q", ("quiet", "bare", "shared"))):
        words += other[:1] + values_of(values, "", "separate-git-dir")
        found += [folder] * (not other)
    return found + paths_in(folder, words)


# The programs that only read or print what their words name. The rules for the
# git config read the words of each other program.
ONLY_READ = NO_READERS + SEARCHES + SETTERS + CD + (
    "[[", ":", "awk", "base64", "basename", "cat", "cmp", "comm", "cut", "diff", "dirname", "du", "false", "file",
    "find", "gsed", "hash", "head", "in", "jq", "man", "md5sum", "nl", "od", "paste", "pgrep", "ps", "read",
    "readlink", "realpath", "sed", "sha256sum", "strings", "tac", "tail", "tr", "true", "type", "wc", "which")
# The programs whose quoted text is no command: a script of their own language, or a text for a person.
OTHER_TEXTS = re.compile(r"(python|perl|ruby|node|php|lua)[\d.]*|yq|gawk|awk|gh|codegraph")
# The subcommands of git whose words are texts, files and commits, and no command.
GIT_TEXTS = ("commit", "diff", "grep", "log", "merge", "notes", "rev-list", "shortlog", "show", "tag")


def plain_word(text):
    return Word(text, text, False, False, [(char, char) for char in text], {})


def text_commands(word):
    """Return the commands in the text of a quoted word, as lists of words. The
    split is coarse: each operator and each blank separates, also in quotes, and
    an empty word is a dash. A text with a continued line is read joined, and then
    also as it is written. In a given reading, the text has the values of the variables. A word
    with no blank is no such text, and a value can have the blank."""
    text = joined_lines(word.value) + ("\n" + word.value) * (CONTINUED in word.value)
    if word.choice:
        Work.done += TEXT_STEPS * len(text) // STEP_SIZE
        text = give_text(text, word.choice)
    if not re.search(r"\s", text):
        return []
    text = VARIABLE.sub(lambda m: expanded(m[0], {}) if m[2] in KNOWN else m[0], text)
    text = re.sub(r"['\"]", "", re.sub(r"(?<!\S)(''|\"\")(?!\S)", "-", text))
    parts = [re.findall(r"[^\s<>]+", part) for part in re.split(r"[;&|()`{}\n]+", text)]
    return [[plain_word(w) for w in part] for part in parts if part]


@once
def names_git_setting(path):
    """Report whether the pattern path names the git config or a hook."""
    users = user_git_files()
    found = [os.path.normpath(path)] if UNKNOWN in path else [p for f in files(path) for p in (f, real(f))]
    return any(is_git_setting(p, users) for p in found)


def check_git_words(words, folders):
    """Refuse a program that does not only read, when words name the git config
    or a hook."""
    if any_path(names_git_setting, words, folders):
        refuse_protected()


def git_dirs(words):
    """Return the git folders that words give the variable GIT_DIR."""
    return [option_word(w, len("GIT_DIR=")) for w in words if w.value.startswith("GIT_DIR=")]


def git_words(args):
    """Return the words of a git command that it can run as a command, and those
    that can name a file that it writes. The words of git config have their own
    rule (see writes_config)."""
    runs, named = [], []
    for options, subcommand, rest in git_parts(args):
        kind = subcommand.value if subcommand else ""
        runs += options
        if kind not in GIT_TEXTS:
            runs += rest
        if kind not in GIT_TEXTS + ("config",) or any(long_option(w.value, "output") for w in rest):
            named += rest
    return runs, named


def check_git_commands(words, args, folder, dirs, behind_git=False):
    """Refuse each git command in words that writes a config or a hook, and the
    first copy over a repository. args are more words of a command that starts in
    words. folder is the folder of the first word, and dirs holds the values of
    GIT_DIR. git gives a git init that it runs its own repository, so behind_git
    refuses each one. A git command in words ends at the next word git, because a
    text can hold many."""
    done, copied = 0, False
    for at, word in enumerate(words):
        name = os.path.basename(re.split("[=!]", word.value)[-1])
        if name not in ("git", "cp", "rsync"):
            continue
        folder, done = last_folder(words[done:at], folder), at
        if name != "git":
            if not copied:
                check_folder_copy(name, words[at + 1:] + args, folder)
            copied = True
            continue
        end = next((i + 1 for i in range(at + 1, len(words)) if words[i].value == "git"), len(words))
        for options, subcommand, rest in git_parts(words[at + 1:end] + args):
            if subcommand and subcommand.value in ("init", "init-db"):
                paths = init_paths(options, rest, last_folder(options, folder)) + paths_in(folder, dirs)
                writes = behind_git or any(map(is_repository, paths))
            else:
                writes = subcommand and writes_config(subcommand.value, rest)
            if writes:
                raise Refusal("git-config", "no member changes a git config or a hook, and runs git init in a repository "
                              "that exists: in a worktree they are those of the main checkout, and they can run a "
                              "command as the user. Ask the lead. For a throwaway repository, put the git commands in "
                              "a script file and run it")


@once
def repository_marks(folder):
    """Return the names in folder that a repository has."""
    return {mark for mark in (".git", "HEAD") if os.path.exists(os.path.join(folder, mark))}


def check_folder_copy(name, args, folder):
    """Refuse a cp or rsync of a folder with a .git, or of a .git, over or into a
    repository that exists. A path that the guard does not know is not checked."""
    def known(words):
        return {f for path in paths_in(folder, words) if UNKNOWN not in path for f in files(path)}

    for into, exact, destinations, sources in copies(name, args):
        targets, marked = known(destinations), [source for source in known(sources) if repository_marks(source)]
        Work.done += len(targets) * len(marked) * FILE
        for target, source in itertools.product(targets, marked):
            contents = exact or name == "rsync" and source.endswith("/")
            if into or not contents and os.path.isdir(target):
                target = os.path.join(target, os.path.basename(source.rstrip("/")))
            if repository_marks(source) & repository_marks(target):
                refuse_protected()


# herdr.

HERDR = ("hc", "herdr", "herdr-core", "herdr-app")


def changed_names(before, words):
    """Return the names of the variables that a command sets or removes. words
    is the command behind its wrappers, and before holds the words in front of
    it: its assignments, and the words of a wrapper such as env -u. It reads each
    word as its braces and its known variables expand."""
    texts = []
    for text in [t for w in before for t in patterns(w)]:
        name, equals, value = text.partition("=")
        if equals and long_option(name, "unset"):
            texts.append(value)
        else:
            texts.append(re.sub("^-[^-u]*u", "", text))
    if words and name_of(words[0]) in SETTERS:
        texts += [t for w in words[1:] for t in patterns(w)]
    return {match.group() for match in map(PARAMETER.match, texts) if match}


def check_hc(words, names):
    """Refuse a change of a variable of herdr, herdr, and a command that
    controls the team or can start claude. With -h or --help as its first word,
    such a command only prints its usage."""
    if any(name.startswith("HC_") for name in names):
        raise Refusal("hc", "do not change HC_* variables")
    name = name_of(words[0]) if words else ""
    command = words[1] if name == "agent-team" and len(words) > 1 else None
    if command and command.built:
        raise Refusal("hc", "the guard cannot know the command of agent-team. No member controls the team or starts "
                      "claude. Write the command out")
    control = (command and command.value in TEAM_COMMANDS
               and not (len(words) > 2 and words[2].value in ("-h", "--help")))
    if control and command.value == "judge":
        raise Refusal("hc", "no member runs `agent-team judge`: it can start claude, which no member runs. Ask the "
                      "user, through the lead, when you need it")
    if name in HERDR or control:
        raise Refusal("hc", "no member runs herdr or controls the team. Use SendMessage for another member, and ask "
                      "the lead for the state of the team")


# Claude Code.

def check_claude(words, names, wrappers):
    """Refuse a change of the variable that names the config folder of claude, and
    claude itself: it can write a program into a config that a later session
    starts. Only claude --version passes. xargs adds arguments that are not in
    words."""
    if "CLAUDE_CONFIG_DIR" in names:
        raise Refusal("claude", "do not change CLAUDE_CONFIG_DIR: it names the config of this session")
    if not words or name_of(words[0]) != "claude":
        return
    version = len(words) == 2 and words[1].value == "--version" and not words[1].built
    if not version or "xargs" in wrappers:
        raise Refusal("claude", "no member runs claude, except `claude --version`: it can change the config of the user "
                      "and of the session. Ask the user, through the lead, to run it")


def check_session(before, words, wrappers):
    """Apply the rules hc and claude to a command and to the words before it (see
    changed_names)."""
    names = changed_names(before, words)
    check_hc(words, names)
    check_claude(words, names, wrappers)


# The record of the last lone cd of the member.

def record_path():
    return os.path.join(STATE, "cd-%s.json" % MEMBER)


def read_record():
    """Return the record of this run, or None when there is none or it cannot
    be read."""
    try:
        with open(record_path(), encoding="utf-8") as file:
            record = json.load(file)
        if record["session"] == SESSION:
            return record
    except (OSError, ValueError, KeyError, TypeError):
        pass
    return None


def drop(path):
    try:
        os.unlink(path)
    except OSError:
        pass


def write_record(target):
    """Replace the record in one step, so that a hook that runs at the same
    time reads a whole one. A record that cannot be written is removed."""
    # Only a lone cd needs tempfile, which takes time to import.
    import tempfile

    temporary = ""
    try:
        os.makedirs(STATE, exist_ok=True)
        handle, temporary = tempfile.mkstemp(dir=STATE)
        with os.fdopen(handle, "w") as file:
            json.dump({"session": SESSION, "target": target}, file)
        os.replace(temporary, record_path())
    except OSError:
        drop(temporary)
        drop(record_path())


def cd_target(words, cwd):
    """Return the folder that a lone cd, pushd or popd goes to, or None when
    the guard cannot know it."""
    if words[0].value != "cd":
        return None
    args, physical = words[1:], False
    while args and args[0].value.startswith("-") and args[0].value != "-":
        option, args = args[0].value, args[1:]
        if option == "--":
            break
        physical = "P" in option
    if not args:
        return real(home())
    word = args[0]
    if word.built or word.value == "-":
        return None
    path = absolute(word, cwd)
    return real(path if physical else os.path.normpath(path))


# The rules for one program.

# The programs that run the command of their arguments: the short options and
# the long options that they take a value for, and the number of words before
# the command. A long option is its name without the two dashes. The table is
# not complete: the guard reads an option that it does not list both ways.
WRAPPERS = {
    "builtin": ("", (), 0),
    "command": ("", (), 0),
    "doas": ("uC", (), 0),
    "env": ("uCSaf", ("unset", "chdir", "argv0", "file"), 0),
    "exec": ("a", (), 0),
    "nice": ("n", ("adjustment",), 0),
    "nohup": ("", (), 0),
    "setsid": ("", (), 0),
    "stdbuf": ("ioe", ("input", "output", "error"), 0),
    "sudo": ("CDghpRrtTUu", ("user", "group", "chdir"), 0),
    "time": ("fo", ("format", "output"), 0),
    "timeout": ("ks", ("kill-after", "signal"), 1),
    "xargs": ("adEILnPs", ("arg-file", "delimiter", "max-args", "max-procs", "max-chars", "process-slot-var"), 0),
}


def name_of(word):
    return os.path.basename(word.value)


# The most options that no table knows that the guard reads in one command. It
# reads each of them both ways, so each one can double the readings.
MAX_UNKNOWN = 8


def sweep(first, step):
    """Return the states where the options end, from the state first. A state
    is a tuple of the place of a word, the number of options that the reading
    guessed, and more. step(state) returns None when the options end at the
    state, or the states after the option at its place. An option that no
    table knows gives two states: it takes the next word as its value, and it
    takes none. A reading with more than MAX_UNKNOWN guesses is refused."""
    ends, seen, pending = [], {first}, [first]
    while pending:
        state = pending.pop()
        following = step(state)
        if following is None:
            ends.append(state)
            continue
        for after in following:
            if after[1] > MAX_UNKNOWN:
                raise too_many_options()
            if after not in seen:
                seen.add(after)
                pending.append(after)
    return ends


def too_many_options():
    return unreadable("too many options that it does not know")


def each_reading(read):
    """Return each reading of words that hold options that no table lists, for
    a reader of options that is not a sweep. read(taking) returns a reading, and
    the places of the options in it that no table lists and that a word
    follows, each with its number of other ways to read the option; taking maps
    a place to the way that the reading takes there, from 1, and a place that it
    does not hold has the way 0. Each such option is read each way (see
    sweep), the reading with way 0 first. A reading whose options give more than
    2 ** MAX_UNKNOWN readings is refused: that is, more than MAX_UNKNOWN
    options that have two ways, and fewer when an option has more. Whether an
    option is such a place depends only on the options before it, so adding the
    places in order gives each reading once."""
    found, pending = [], [()]
    while pending:
        chosen = pending.pop()
        reading, places = read(dict(chosen))
        if math.prod(ways + 1 for _, ways in places) > 1 << MAX_UNKNOWN:
            raise too_many_options()
        found.append(reading)
        last = chosen[-1][0] if chosen else -1
        pending += [chosen + ((place, way),) for place, ways in places if place > last for way in range(1, ways + 1)]
    return found


# The ways to read an option that no table lists: it takes the next word, or none.
GUESS = ((0, True), (1, True))


def readings(words, at, unknown, ways):
    """Return the places and the guess counts after the option at words[at].
    ways holds a pair of the number of words that the option takes and whether
    the reading guessed it, for each way to read the option. A guessed option
    does not take the last word: that leaves nothing to judge, and the reading
    that takes none judges it."""
    return [(at + 1 + takes, unknown + guessed) for takes, guessed in sorted(ways)
            if not (guessed and takes and at + 1 + takes >= len(words))]


def option_step(name, words):
    """Return the step of sweep for the options of the wrapper name in words,
    with the states (place, guesses, after --)."""
    short, long, _ = WRAPPERS[name]

    def step(state):
        at, unknown, closed = state
        if closed or at >= len(words) or not words[at].value.startswith("-"):
            return None
        option = words[at].value
        if option == "--":
            return [(at + 1, unknown, True)]
        if name == "command" and re.match(r"-[pvV]*[vV]", option):
            return []
        if option.startswith("--"):
            if name == "env" and long_option(option, "split-string"):
                raise shell_refusal()
            known = "=" in option or long_option(option, *long)
            ways = [("=" not in option, False)] if known else GUESS
        else:
            reads = cluster_reads(option, short)
            if name == "env" and any(option[end] == "S" for end, _ in reads):
                raise shell_refusal()
            ways = read_ways(reads)
        return [(place, n, False) for place, n in readings(words, at, unknown, ways)]

    return step


def wrapper_ends(name, words, unknown):
    """Return the places where the words of the wrapper name end and its
    command starts, each with the number of guesses of its reading. env reads
    its options again after each assignment, and timeout after its duration,
    as the env and the timeout of uutils do."""
    step = option_step(name, words)

    def ends_from(at, n):
        return [(a, m) for a, m, _ in sweep((at, n, False), step)]

    pending, ends = ends_from(1, unknown), set()
    while pending:
        at, n = pending.pop()
        if name in ("env", "sudo") and at < len(words) and ASSIGNMENT_WORD.match(words[at].value):
            pending += ends_from(at + 1, n) if name == "env" else [(at + 1, n)]
        else:
            ends.add((at, n))
    before = WRAPPERS[name][2]
    if before:
        ends = {end for at, n in ends for end in ends_from(at + before, n)}
    return sorted(ends)


def unwrap(words):
    """Return each reading of the command that words run behind wrappers, as a
    pair of the command and the tuple of the wrappers. An option of a wrapper
    that its table does not know gives two readings (see sweep), the one with
    the fewest words taken first. A command that only looks up a name has no
    reading."""
    found, pending = [], [(words, (), 0)]
    while pending:
        current, wrappers, unknown = pending.pop()
        if not current or current[0].built or name_of(current[0]) not in WRAPPERS:
            found.append((current, wrappers))
            continue
        name = name_of(current[0])
        pending += [(current[at:], wrappers + (name,), n) for at, n in wrapper_ends(name, current, unknown)]
    return sorted(found, key=lambda reading: -len(reading[0]))


def long_option(value, *names):
    """Report whether value is one of the long options names, or a short form
    of it, as git and GNU programs read them."""
    option = value.split("=")[0]
    return len(option) > 2 and any(("--" + name).startswith(option) for name in names)


def has(short, long, letters, *names):
    """Report whether the options hold one of the short option letters, or one of
    the long options names."""
    return any(letter in short for letter in letters) or any(long_option(v, *names) for v in long)


def values_of(values, letter, *names):
    """Return the values of the short option letter and of the long options names,
    from the values of read_options."""
    return [w for option, w in values if option == letter or long_option(option, *names)]


def cluster_reads(option, letters, known=""):
    """Return the ways to read the short option letters of option, as pairs of
    the place of the last letter that the reading gives and whether its value
    is the next word. A letter of letters takes a value and ends the cluster. A
    letter of known takes none. A letter that no table lists takes the rest of
    the cluster, or the next word when it is the last, or takes none (see
    sweep). The last way is the one where no such letter takes a word."""
    reads = []
    for at, letter in enumerate(option[1:], 1):
        if letter not in known:
            reads.append((at, at == len(option) - 1))
        if letter in letters:
            return reads
    return reads + [(len(option) - 1, False)]


def read_ways(reads):
    """Return the ways to read an option from its cluster_reads: a reading
    guessed it when there is more than one."""
    return {(takes_next, len(reads) > 1) for _, takes_next in reads}


def option_word(word, at):
    """Return the part of word from the place at on, as a word."""
    parts, left = [], at
    for text, kind in word.parts:
        parts.append((text[left:], kind))
        left = max(0, left - len(text))
    part = Word(word.value[at:], word.bare[at:], word.built, word.quoted, parts, word.texts, word.splits)
    part.open, part.choice = word.open, word.choice
    return part


def read_options(words, letters, names, taking, flags=("", ())):
    """Return a reading of the options of words, and the places of the options
    in it that no table lists and that a word follows (see each_reading). A
    reading is the short option letters and the long options before --, the
    other words, and a pair of each option with a value, as the letter or as
    the long option written, and its value. A letter of letters takes a value,
    and so does each long option of names. The letters and long options of
    flags, a pair, are known to take no value, so they have one reading. A long
    option at a place of taking takes the next word. A cluster of short options
    is read as the wrappers read it (see cluster_reads): at a place of taking, the
    way is the number of the read that gives the cluster its end, and a letter
    that no table lists takes the rest of the cluster or the next word. No other
    option that no table lists takes a word. Such an option does not take the
    last word."""
    Work.done += 1
    flag_letters, flag_names = flags
    short, long, other, values, places = set(), [], [], [], []
    i = 0
    while i < len(words):
        at, word = i, words[i]
        value = word.value
        i += 1
        if value == "--":
            other += words[i:]
            break
        if value.startswith("--"):
            long.append(value)
            name, equals, _ = value.partition("=")
            if long_option(name, *names):
                taken = [option_word(word, len(name) + 1)] if equals else words[i:i + 1]
                i += not equals
                values += [(name, w) for w in taken]
            elif not equals and i + 1 < len(words) and not long_option(name, *flag_names):
                places.append((at, 1))
                i += taking.get(at, 0)
        elif value.startswith("-") and len(value) > 1:
            reads = cluster_reads(value, letters, flag_letters)
            guesses = [read for read in reads[:-1] if not (read[1] and i + 1 >= len(words))]
            if guesses:
                places.append((at, len(guesses)))
            end, takes_next = guesses[taking[at] - 1] if at in taking else reads[-1]
            given = value[1:end + 1]
            short.update(given)
            if given[-1] in letters:
                taken = words[i:i + 1] if takes_next else [option_word(word, len(given) + 1)]
                values += [(given[-1], w) for w in taken]
            i += takes_next
        else:
            other.append(word)
    return (short, long, other, values), places


def options_of(words, letters, names=()):
    """Return the reading of the options of words in which no option that no
    table lists takes a word (see read_options), as the short options, the long
    options and the other words. A caller that a second reading cannot change
    uses it."""
    return read_options(words, letters, names, {})[0][:3]


def option_readings(words, letters, names=(), flags=("", ())):
    """Return each reading of the options of words (see each_reading), each as
    read_options gives it. A caller that must refuse a reading refuses when one
    of them is refused."""
    return each_reading(lambda taking: read_options(words, letters, names, taking, flags))


# The short options of a shell that take a value.
SHELL_VALUES = "oO"


def shell_refusal():
    return Refusal("shell", "do not run `sh -c`, `eval` or a shell that reads its input, and do not build a "
                   "program name. Write the commands in the call, or put them in a script file and run it")


# The files that give a program its standard input, or a descriptor that a
# process substitution made.
INPUT_FILE = re.compile(r"//?(dev/(stdin|fd/\d+)|proc/(\d+|self|thread-self)/(task/\d+/)?fd/\d+)")


def shell_step(args):
    """Return the step of sweep for the options of a shell, with the states
    (place, guesses, after --, reads its input)."""

    def step(state):
        at, unknown, closed, reads_input = state
        if closed or at >= len(args):
            return None
        value = args[at].value
        if value in ("--", "-"):
            return [(at + 1, unknown, True, reads_input)]
        if value in ("--help", "--version"):
            return []
        if len(value) < 2 or value[0] not in "-+":
            return None
        if value.startswith("--"):
            known = "=" in value or value in ("--init-file", "--rcfile")
            ways = [(value in ("--init-file", "--rcfile"), False)] if known else GUESS
        else:
            if value[0] == "-" and "c" in value:
                raise shell_refusal()
            reads_input = reads_input or value[0] == "-" and "s" in value
            ways = read_ways(cluster_reads(value, SHELL_VALUES))
        return [(place, n, False, reads_input) for place, n in readings(args, at, unknown, ways)]

    return step


def check_shell(args, cwd):
    """Refuse a shell with -c, with no script file, or with a script file that
    is its input. An option that no table knows is read both ways (see sweep)."""
    for at, _, _, reads_input in sweep((0, 0, False, False), shell_step(args)):
        if reads_input or at >= len(args):
            raise shell_refusal()
        if at < len(args):
            check_script_file(args[at], cwd)


def check_script_file(script, cwd):
    """Refuse a script file that is the standard input or a process
    substitution. A path that the guard does not know is not checked."""
    if script.built and script.value.startswith("<(") or INPUT_FILE.fullmatch(os.path.normpath(absolute(script, cwd))):
        raise shell_refusal()


def source_step(args):
    """Return the step of sweep for the options of source and the dot, with the
    states (place, guesses, after --). No table knows an option of them, so each
    option is read both ways."""

    def step(state):
        at, unknown, closed = state
        if closed or at >= len(args) or len(args[at].value) < 2 or args[at].value[0] != "-":
            return None
        if args[at].value == "--":
            return [(at + 1, unknown, True)]
        ways = GUESS[:1] if "=" in args[at].value else GUESS
        return [(place, n, False) for place, n in readings(args, at, unknown, ways)]

    return step


def check_source(args, cwd):
    """Refuse source and the dot with a script file of a shell that reads its
    input. The script file is the first word after the options, and an option
    is read both ways (see sweep)."""
    for at, _, _ in sweep((0, 0, False), source_step(args)):
        if at < len(args):
            check_script_file(args[at], cwd)


def read_git_options(args, taking):
    """Return a reading of the options of git before its subcommand (see
    read_options): the options, the subcommand and the arguments of it, and the
    places of the options that no table lists and that a word follows."""
    places, i = [], 0
    while i < len(args) and args[i].value.startswith("-") and args[i].value not in ("--help", "--version"):
        value = args[i].value
        if value in ("-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env"):
            i += 2
        elif "=" in value or i + 2 >= len(args):
            i += 1
        else:
            places.append((i, 1))
            i += 1 + taking.get(i, 0)
    if i >= len(args):
        return (args, None, []), places
    return (args[:i], args[i], args[i + 1:]), places


def git_parts(args):
    """Return each reading of the options of git before its subcommand, as the
    options, the subcommand and the arguments of it. An option that no table
    lists is read both ways (see sweep), and does not take the last word."""
    return each_reading(lambda taking: read_git_options(args, taking))


def forced_push(args):
    return any(has(short, long, "f", "force", "force-with-lease", "mirror")
               or any(word.value.startswith("+") for word in other)
               for short, long, other, _ in option_readings(args, *READERS["git push"]))


def removing_push(args):
    """Return why git push with args can remove a ref of the remote, or None: it
    sends nothing to a named ref, or --prune makes the remote like the local side.
    forced_push refuses --mirror. A variable can hold an option."""
    removes = "this push can remove a branch or a tag of the remote"
    for short, long, other, _ in option_readings(args, *READERS["git push"]):
        if has(short, long, "d", "delete", "prune"):
            return removes
        for word, text in [(w, t) for w in other for t in split_patterns(w)]:
            if re.match(r"\+?:.", text):
                return removes
            if text.lstrip("+").startswith((UNKNOWN, "-")):
                return "the guard cannot know the ref '%s', so %s" % (shown(word), removes)
    return None


def forced_delete(args):
    return any("D" in short or has(short, long, "d", "delete") and has(short, long, "f", "force")
               for short, long, _, _ in option_readings(args, *READERS["git branch"]))


ALWAYS = "always"

# The options that take no value, of the programs that the guard knows them for:
# a reading does not guess that such an option takes a word.
# The options of git clean (git clean -h of git 2.53.0).
GIT_CLEAN_FLAGS = ("dfinqxX", ("quiet", "dry-run", "force", "interactive"))

# The options of shred that take no value.
SHRED_FLAGS = ("fuvxz", ("force", "remove", "verbose", "exact", "zero"))

# The options of chmod, chown and chgrp that take no value.
OWNER_FLAGS = ("cfvRhHLP", ("changes", "silent", "quiet", "verbose", "recursive", "preserve-root",
                            "no-preserve-root", "dereference", "no-dereference"))

NO_FLAGS = ("", ())

# The programs, other than the wrappers and FILE_WRITERS, and the subcommands of
# git whose options the guard reads both ways: the short options and the long
# options that take a value, and the options that take none.
READERS = {
    "chgrp": ("", (), OWNER_FLAGS),
    "chmod": ("", (), OWNER_FLAGS),
    "chown": ("", (), OWNER_FLAGS),
    "git branch": ("u", ("set-upstream-to", "sort", "format", "points-at"), NO_FLAGS),
    "git clean": ("e", ("exclude",), GIT_CLEAN_FLAGS),
    "git push": ("o", ("push-option", "repo", "receive-pack", "exec"), NO_FLAGS),
    "rsync": ("BefMT", (), NO_FLAGS),
    "sed": ("efl", ("expression", "file", "line-length"), NO_FLAGS),
    "shred": ("ns", ("iterations", "size", "random-source"), SHRED_FLAGS),
}


def destructive_paths(name, args):
    """Yield, for each reading of the options of args (see each_reading) that
    rule 1 names, ALWAYS for one that is never allowed, else the paths that
    must be literal and not broad. A command that no reading names yields
    nothing."""
    if name in ("chmod", "chown", "chgrp"):
        # A mode such as -w looks like options.
        mode_option = any(re.fullmatch(r"-[rwxXstugo,+=0-7]+", w.value) for w in args)
        for short, long, other, _ in option_readings(args, *READERS[name]):
            if has(short, long, "R", "recursive"):
                first = 0 if mode_option or any(long_option(v, "reference") for v in long) else 1
                yield other[first:] or ALWAYS
    elif name == "rsync":
        for _, long, other, _ in option_readings(args, *READERS[name]):
            # rsync takes no abbreviation of a long option. --del is the one
            # short name that it has, and --delay-updates is another option.
            if any(v == "--del" or v.startswith("--delete") for v in long):
                yield other[-1:] or ALWAYS
    elif name == "dd":
        paths = [option_word(w, 3) for w in args if w.value.startswith("of=")]
        if paths:
            yield paths
    elif name == "shred":
        for _, _, other, _ in option_readings(args, *READERS[name]):
            yield other or ALWAYS
    elif name == "docker":
        words = [w.value for w in args]
        if "system" in words and "prune" in words[words.index("system"):]:
            yield ALWAYS
    elif name == "git":
        for _, subcommand, rest in git_parts(args):
            if subcommand is not None and subcommand.value == "clean":
                for short, long, other, _ in option_readings(rest, *READERS["git clean"]):
                    if has(short, long, "f", "force") and not has(short, long, "n", "dry-run"):
                        yield other or ALWAYS


def destructive_refusal(name):
    return Refusal("destructive", "%s can remove or change many files, so give it only literal absolute paths "
                   "below the project, the work folder or a temporary folder" % name)


# Removals.

# The programs that take away only a file, or a folder with no entry. For each
# other one, an empty value in "<folder>/$f" is the whole folder. The rule
# destructive refuses shred on each path that a variable builds.
FILE_REMOVERS = ("rm", "rmdir", "unlink")
# The programs that go into a folder that a link names.
FOLLOWERS = ("find", "rsync", "tar")
# A word for the names that a program reads from a file or from its input.
LISTED = Word("a list of names", "", True, False, [("", UNKNOWN)], {})


def removed_words(name, args):
    """Yield, for each reading of the options of args, the words of the paths that
    the program name takes away. The table comes from the runs of each option of
    29 programs (TestGuardRemoversComeFromHelp)."""
    if name in ("rm", "unlink", "rmdir"):
        short, long, other = options_of(args, "")
        if has(short, long, "p", "parents"):  # Only rmdir has this option.
            other = [plain_word(re.match("/*[^/]*", w.value)[0]) for w in other]
        yield other
    elif name == "shred":
        for short, long, other, _ in option_readings(args, *READERS[name]):
            if has(short, long, "u", "remove"):
                yield other
    elif name == "mv":
        for _, _, _, sources in copies(name, args):
            yield sources
    elif name == "rsync":
        for _, long, other, _ in option_readings(args, *READERS[name]):
            if any(v in ("--del", "--force") or v.startswith("--delete") for v in long):
                yield other[-1:]
            if any(v in ("--remove-source-files", "--remove-sent-files") for v in long):
                yield other[:-1]
    elif name == "tar" and any(long_option(w.value, "remove-files", "recursive-unlink") for w in args):
        # The first word can be a cluster with no dash.
        cluster = args[0].value.partition("=")[0]
        listed = "T" in cluster or not cluster.startswith("-") and "C" in cluster or any(
            long_option(w.value, "files-from", "add-file") or re.match("-[A-Za-z]*T", w.value) for w in args)
        folders = [value for _, values in folder_options(args) for value in values]
        kept = [w for w in args if not w.value.startswith("-")]
        # With --recursive-unlink, tar takes away what is in the folder of an option.
        if not any(long_option(w.value, "recursive-unlink") for w in args):
            kept = [w for w in kept if w not in folders]
        yield kept + [LISTED] * (listed or len(folders) > 1)
    elif name == "zip":
        short, long, other = options_of(args, "")
        if has(short, long, "m", "move"):
            # The first word is the archive, or the value of an option.
            yield other[1:] + [LISTED] * has(short, long, "@", "names-stdin")


def removal_refusal(why):
    if GIT_CLASS == COORDINATOR:
        places = ("The lead removes files in its data folder, in a task folder outside worktrees/, and below a temporary "
                  "folder. Remove a worktree with `git worktree remove` first. For another place, ask the user")
    else:
        places = ("A member removes files only in %s, in its own data or probe folder in outputs/, and below a temporary "
                  "folder. Give the path as text, or set its variable one time with `NAME=<text>` in the same call. For "
                  "another place, ask the lead" % ("its own worktree" if GIT_CLASS else "the project"))
    return Refusal("removal", "%s. %s" % (why, places))


def recursive(args):
    short, long, _ = options_of(args, "")
    return "r" in short or has(short, long, "R", "recursive")


def path_refusal(word, why):
    return Refusal("destructive", "'%s' %s" % (shown(word), why))


def unguarded(word):
    """Return word with each ${x:?} as ${x} when bash surely sets each variable of it:
    a value from outside the call can name each place."""
    if not word.known:
        return word
    word = copy.copy(word)
    word.parts = [(re.sub(r"(?s):\?.*", "}", text) if kind == UNKNOWN else text, kind) for text, kind in word.parts]
    return word


# The options of shopt, and the variable, that can make a glob name more files
# (TestGuardGlobSettingsAgreeWithBash).
GLOB_SETTINGS = re.compile("dotglob|globasciiranges|globstar|nocaseglob|GLOBIGNORE")


def changes_globs(commands, readings):
    """Report whether a command of commands can change which files a glob names: the
    call names a setting of globs, or it can change one that it does not show.
    readings has the readings of each command (see Call)."""
    return (any(c.globs or any(GLOB_SETTINGS.search(w.value) for w in c.words) for c in commands)
            or changing_words(commands) is None
            or any(words and name_of(words[0]) == "shopt" and any(w.built for w in words)
                   for c in commands for words, _ in readings[id(c)]))


# What can stand in double quotes as plain text.
QUOTED_TEXT = r'(?:[^"$`\\]|\\[^\n])*'
# The simple form of a word of a recursive rm: a variable at the start of a text in double
# quotes, plain text, and a last /*. It lists what passes, so each other form is refused.
SIMPLE_WORD = re.compile(
    r'(?:"\$(?:%(name)s|\{%(name)s(?::\?[^"\'$`\\{}]*)?\})%(text)s")?'
    r'(?:[\w.:=@%%+,^#-]|/(?!\*\Z)|(?<=.)~|\\[^\n]|\'[^\']*\'|"%(text)s")*(?:/\*)?'
    % {"name": r"[A-Za-z_][A-Za-z0-9_]*", "text": QUOTED_TEXT}, re.S)


def check_simple(word):
    """Refuse word of a recursive rm when it is not in the simple form, with the first part
    that is not."""
    rest = word.raw[SIMPLE_WORD.match(word.raw).end():]
    if not rest:
        return
    if rest.startswith(("$'", '$"')):
        part = "a text in `$'...'` or `$\"...\"`, which bash changes"
    elif rest[0] in '$"`':
        part = "a variable or a substitution that is not one variable in double quotes at its start"
    elif rest[0] == "{":
        part = "a brace"
    elif rest[0] in "*?[":
        part = "a wildcard that is no last `/*`"
    else:
        part = "the character %s with no quotes" % rest[0]
    raise path_refusal(word, "has %s, and a recursive rm passes only in a simple form. Write each path out, as in "
                       "`rm -r -- /tmp/x/a`, or start it with one variable in double quotes that the same call sets, as in "
                       "`rm -r -- \"${D:?}\"/*`" % part)


def check_recursive(args, words, behind, globs_change):
    """Refuse a recursive rm with args, which takes away words, when the call does not
    say which paths go, or when one of them can hold more than the member made. behind
    is true when another program starts rm."""
    if behind:
        raise Refusal("destructive", "do not run a recursive rm behind another program: the paths come when it runs. "
                      "Write each path in full")
    for word in args:
        check_simple(word.whole)
    for word in words:
        # The simple form gives one path. An error here ends the guard, which refuses the call.
        [path] = patterns(word)
        if not word.known or UNKNOWN in path:
            raise Refusal("destructive", "the guard cannot know the path '%s': its value can be empty. Write the path out, or "
                          "set the variable before, one time, with `NAME=<text>` as a command of its own. For a folder of "
                          "`mktemp -d`, write `\"${D:?}\"`. Another command of the call can also change the variable: "
                          "arithmetic, `IFS`, `coproc`, `[ ]` with a variable that has no quotes, a command such as `source`, "
                          "`eval` or `trap`, or a builtin such as `export` with a variable. Quote the variable there, or put "
                          "the `rm` in a call of its own" % shown(word))
        if MADE in path and ".." in path.split("/"):
            raise path_refusal(word, "has .. behind the result of `mktemp`. Write the path out")
        if not path.startswith("/"):
            raise path_refusal(word, "is no absolute path. Write each path in full")
        if globs_change and has_glob(path):
            raise path_refusal(word, "has a glob, and another command of the call can change which files it names, as "
                               "`shopt -s dotglob`, `GLOBIGNORE` and `source` can. Write the names out, or put the `rm` in "
                               "a call of its own")
        check_wide(word, path)


def check_wide(word, path):
    """Refuse a recursive rm of path, which word gives, when it can take more than the
    member made. The only glob of path is a last /*."""
    if has_glob(path) and holds_much(real(unquoted(os.path.dirname(path)))):
        raise path_refusal(word, "can name the files of other sessions. Write the names out")
    for file in files(path):
        for target in taken(file):
            if holds_much(target):
                raise path_refusal(word, "holds more than your own files. Remove what is in it by name")
            if repository_at(target) or in_git_folder(target):
                raise path_refusal(word, "is the top of a repository or a .git, or is in a .git or a bare repository. Remove "
                                   "other files by name")


def entry(path):
    """Return the real path of the entry that path names: the links of its folder
    are followed, and the entry is not."""
    folder, name = os.path.split(path.rstrip("/"))
    return real(path) if name in ("", ".", "..") else os.path.join(real(folder), name)


def taken(path, follows=False):
    """Return the paths that a removal of path takes away: its entry, and the target of a
    link when the program follows it, as rm does when a slash ends path."""
    return {entry(path), real(path)} if follows or path.endswith("/") else {entry(path)}


def unknown_part_allowed(path, name):
    """Report whether the program name can remove path, a pattern with UNKNOWN: it
    has a start in an own place, and no .. after it. The unknown part can name
    each entry below the start, also a worktree when the start is a task folder.
    It can be a link, and it can be empty."""
    at = path.index(UNKNOWN)
    start = real(os.path.dirname(path[:at]))
    return (".." not in path[at:].split("/") and name not in FOLLOWERS
            and all(own_place(os.path.join(start, below)) for below in ("x", "worktrees/x/x"))
            and (name in FILE_REMOVERS or own_place(entry(path.replace(UNKNOWN, "")))))


@once
def removal_limit(path, follows):
    """Return the rule that refuses a removal of the pattern path, or ""."""
    # A glob can also name a file that is not there yet.
    fixed = unquoted(os.path.join(os.path.dirname(path), "x"))
    for file in files(path) + ([fixed] if has_glob(path) else []):
        for target in taken(file, follows):
            if holds_protected(target):
                return "protected"
            if not own_place(target):
                return "removal"
    return ""


def check_removal(name, words, folder):
    """Refuse the program name, in folder, when it takes away a path of words that
    is a protected file or in no own place."""
    for word, text in [(w, t) for w in words for t in split_patterns(w)]:
        path = path_below(folder, text)
        if UNKNOWN in path:
            if not unknown_part_allowed(path, name):
                raise removal_refusal("the guard cannot know the path '%s'" % shown(word))
            continue
        limit = removal_limit(path, name in FOLLOWERS)
        if limit == "protected":
            refuse_protected()
        if limit:
            raise removal_refusal("'%s' is not a place where %s removes files" % (
                shown(word), "the lead" if GIT_CLASS == COORDINATOR else "this member"))


def check_sed(args):
    for short, long, _, _ in option_readings(args, *READERS["sed"]):
        if has(short, long, "i", "in-place"):
            raise Refusal("sed", "do not use `sed -i`. Change a file with the Edit or Write tool")


PRINT_ADDRESS = r"(?:\d+(?:~\d+)?|\$|/(?:\\.|[^\\/])*/[IM]?)"
PRINT = re.compile(r"(?:%s(?:\s*,\s*(?:%s|[+~]\d+))?\s*)?(?:!\s*)?p" % (PRINT_ADDRESS, PRINT_ADDRESS))


def printed_files(args):
    """Return the files of a sed whose script only prints lines, as `sed -n
    1,40p file` does. Return None for each other sed, and for a script that
    the guard cannot read."""
    quiet, scripts, files, i = False, [], [], 0
    while i < len(args):
        value = args[i].value
        i += 1
        if value == "--":
            files += args[i:]
            break
        if value.startswith("--"):
            name, equals, given = value.partition("=")
            if long_option(name, "quiet", "silent"):
                quiet = True
            elif long_option(name, "file"):
                return None
            elif long_option(name, "expression", "line-length"):
                if not equals:
                    given, i = (args[i].value if i < len(args) else ""), i + 1
                if long_option(name, "expression"):
                    scripts.append(given)
        elif value.startswith("-") and len(value) > 1:
            for at, letter in enumerate(value[1:], 1):
                quiet = quiet or letter == "n"
                if letter in "efl":
                    given = value[at + 1:]
                    if not given:
                        given, i = (args[i].value if i < len(args) else ""), i + 1
                    if letter == "f":
                        return None
                    if letter == "e":
                        scripts.append(given)
                    break
        else:
            files.append(args[i - 1])
    if not scripts:
        if not files:
            return None
        scripts, files = [files[0].value], files[1:]
    parts = [p for script in scripts for p in map(str.strip, re.split(r"[;\n]", script)) if p]
    return files if quiet and parts and all(PRINT.fullmatch(p) for p in parts) else None


def task_file(path):
    """Report whether path is a file of the work folder that the members read
    with the Read tool: each file of it, except one below the worktrees of a
    task and one below a probe or data folder of its outputs folder."""
    parts = work_parts(real(path))
    exempt = (len(parts) > 2 and parts[1] == "worktrees"
              or len(parts) > 3 and parts[1] == "outputs" and parts[2].startswith(("probes-", "data-")))
    return bool(parts) and not exempt and os.path.isfile(path)


@once
def names_task_file(path):
    """Report whether a file that the pattern path names is a task file."""
    return any(map(task_file, files(path)))


def check_task_read(command, read, cwd):
    """Refuse a cat, or a sed that only prints, that shows a task file in the
    output of the call. The auto mode of Claude Code can refuse such a read and
    give no reason. A command in a pipe, a substitution or a file is not
    refused: its output does not reach the call."""
    if command.hidden:
        return
    for word in read + [target for op, target in command.redirects if op in ("<", "<>")]:
        path = absolute(word, cwd)
        if names_task_file(path if word.built and GLOB.search(word.value) else literal(path)):
            raise Refusal("task-read", "Read task files with the Read tool, one file per call.")


def check_cat(command, args):
    """Refuse a cat that waits for input. Return its files."""
    _, long, other = options_of(args, "")
    files = [w for w in other if w.value != "-"]
    fed = command.fed or any(op in READS for op, _ in command.redirects)
    if not files and not fed and not {"--help", "--version"} & set(long):
        raise Refusal("no-input", "`cat` with no file waits for input that never comes. Give it a file")
    return files


# The values of the variables of a call. The guard judges a call as it is written, and then one
# more time for each choice of the values that its variables can have (docs/20-config-generator.md,
# "Calls with a variable").

# A variable that has no value, for the operator of an expansion such as ${x:-text}.
UNSET = object()
# The most values of all variables of a call, and the most given readings of it.
MAX_VALUES = 1000
# The most steps of the given readings of a call: one for each program, also behind a wrapper or -exec, for each reading
# of the options of a program and for each STEP_SIZE characters, and parts of one for the words, and for the
# paths that the rules judge (see WORD). A quoted text that a program runs counts TEXT_STEPS times, because the
# guard reads it again.
MAX_WORK = 11000
STEP_SIZE = 50
TEXT_STEPS = 3
# The start of an expansion of a variable: $x, ${x} or ${x with an operator behind it. An argument of the shell and $! can
# have no value, so they count with an operator: the text behind it is in the call.
EXPANSION = re.compile(r"\$(?:([A-Za-z_]\w*)|\{([A-Za-z_]\w*|(?:\d+|[@*!])(?=:?[-=+?]))(?:\}|(:?[-=+?])))", re.A)
# What the look for the } of an expansion reads as one: an escape, a quoted text, the start of another one, and a }.
INSIDE = re.compile(r"\\.|'[^']*'|\"(?:\\.|[^\"\\])*\"|\$\{|\}", re.S)


def too_many_values():
    """Return the refusal of a call past a limit on its values, its readings or its steps."""
    refusal = unreadable("its variables can have too many values")
    refusal.advice = FROM_LIMIT
    return refusal


def spend(steps):
    """Count steps, and refuse the call past the limit."""
    Work.done += steps
    if Work.done > MAX_WORK:
        raise too_many_values()


# One text stands in many readings of a call.
@functools.lru_cache(maxsize=None)
def expansions(text):
    """Return each expansion of a variable in text: its start, its end, the name, the operator and the text behind
    it. It is the one reader of an expansion for a given reading. A changed value, such as ${x%y}, is none."""
    found, at = [], 0
    while match := EXPANSION.search(text, at):
        at, name, operator = match.end(), match[1] or match[2], match[3] or ""
        depth, end = 1 if operator else 0, at
        while depth:
            token = INSIDE.search(text, end)
            if not token:
                break
            end = token.end()
            depth += {"${": 1, "}": -1}.get(token[0], 0)
        else:
            found.append((match.start(), end, name, operator, text[at:end - 1]))
            at = end
    return found


def whole_expansion(text):
    """Return the name, the operator and the text behind it of the expansion that text is, as a list of one, or an
    empty list."""
    text = text.replace(CONTINUED, "")
    return [found[2:] for found in expansions(text)[:1] if found[:2] == (0, len(text))]


def behind_parts(text):
    """Return the read_parts of text. A text that the guard cannot read is one part that is not known."""
    return read_parts(text) or ([(text, UNKNOWN)], [0])


def at_home(parts, at):
    """Report whether bash reads the part of parts at the place at as the home folder: a ~ with no quotes at the
    start of a word or of a value, also of one that a brace makes."""
    if parts[at] != ("~", "~"):
        return False
    before = next((parts[i][1] for i in range(at - 1, -1, -1) if parts[i][0] or parts[i][1] == "\0"), "")
    after = "".join(text for text, _ in parts[at + 1:at + 2])[:1]
    return before in ("", "{", ",", "=") and after in ("", "/", "}", ",")


# A ~ that a shell reads as the home folder, in a text that it runs.
TEXT_HOME = re.compile(r"(?<![^\s=;&|()<>`])~(?=[/\s;&|()<>`]|$)")


def used_names(parts, texts, home):
    """Return each variable that parts use, with whether an operator asks if it has a value. With texts, it reads a
    quoted text too: a program can run it. With home, a ~ uses HOME."""
    found = set()
    for at, (text, kind) in enumerate(parts):
        if home and texts and kind in (UNKNOWN, "\0") and TEXT_HOME.search(text):
            found.add(("HOME", False))
        if kind == UNKNOWN or texts and kind == "\0":
            for name, operator, behind in whole_expansion(text) if kind == UNKNOWN else [e[2:] for e in expansions(text)]:
                found.add((name, operator not in ("", "?", ":?")))
                if behind and operator[-1] != "?":
                    found |= used_names(behind_parts(behind)[0], False, True)
        elif home and at_home(parts, at):
            found.add(("HOME", False))
    return found


def choices(used, values):
    """Yield each choice of a value for the variables of used, as used_names gives them. values has the values of each
    variable, and None for one that is not known. A variable with no value in the choice stays as it is written."""
    options = {}
    for name in sorted({name for name, _ in used}):
        found = values.get(name, [])
        if (name, True) in used:
            found = (found or [None]) + [UNSET]
        if any(value is not None for value in found):
            options[name] = found
    if math.prod(map(len, options.values())) > MAX_VALUES:
        raise too_many_values()
    for chosen in itertools.product(*options.values()):
        yield dict(zip(options, chosen))


def give_parts(parts, splits, choice, outside=True):
    """Return parts with the values of choice in place, as triples of a text, its kind and whether bash splits it at a
    blank. splits holds the places of the expansions outside quotes. With outside false, parts stand in double quotes."""
    found, splits = [], set(splits)
    for at, (text, kind) in enumerate(parts):
        if kind == UNKNOWN:
            free = outside and at in splits
            given = value_of(text, choice, free)
            found += [(text, kind, free)] if given is None else given
        elif outside and "HOME" in choice and at_home(parts, at):
            home_text = choice["HOME"] if isinstance(choice["HOME"], str) else ""
            found += [(char, "\0", False) for char in home_text or text]
        elif text or kind == "\0":
            found.append((text, kind if outside else "\0", False))
    return found


def value_of(text, choice, outside):
    """Return the parts that the expansion text gives with the values of choice, as give_parts does, or None when they
    are not known."""
    for name, operator, behind in whole_expansion(text):
        value = choice.get(name)
        empty = value is UNSET or value == "" and operator[:1] == ":"
        if operator[-1:] == "+":
            behind, value = ("", UNSET) if empty else (behind, UNSET)
        elif operator[-1:] in ("", "?") or not empty:
            if value is None or empty:
                return None
            return [(char, UNKNOWN if char == UNKNOWN else "\0", outside) for char in value]
        parts, splits = behind_parts(behind)
        # bash splits the text behind an operator too, but reads no brace in it.
        return [(part, "\0" if kind in "{}," else kind, split or outside and kind not in ("\0", UNKNOWN))
                for part, kind, split in give_parts(parts, splits, choice, outside)]
    return None


def give_text(text, choice):
    """Return the quoted text with the values of choice in place. A ~ of the text is HOME, and one in a value is a ~."""
    if choice.get("HOME") and choice["HOME"] is not UNSET:
        text = TEXT_HOME.sub(lambda _: choice["HOME"], text)
    found, last = [], 0
    for start, end, *_ in expansions(text):
        given = value_of(text[start:end], choice, True)
        if given is not None:
            found += [text[last:start]] + [part for part, _, _ in given]
            last = end
    return "".join(found) + text[last:]


def split_parts(parts):
    """Return the lists of parts that bash makes of parts: it splits a value outside quotes at each blank."""
    found = [[]]
    for text, kind, split in parts:
        if split and kind != UNKNOWN and text.isspace():
            found.append([])
        else:
            found[-1].append((text, kind, split))
    return [part for part in found if part]


def give(word, choice, names, splits=True):
    """Return the words that bash makes of word with the values of choice, or word itself when it uses none of them. names
    has the variables that it uses. Each word stays built. A value with a part that is not known is not used when the
    reading as written knows the whole text, as for a file in the folder of a mktemp."""
    choice = {name: choice[name] for name in names if name in choice and not (
        isinstance(choice[name], str) and UNKNOWN in choice[name] and UNKNOWN not in word.texts.get(name, UNKNOWN))}
    if not choice:
        return [word]
    parts, found = give_parts(word.parts, word.splits, choice), []
    for made in split_parts(parts) if splits else [parts]:
        value, bare = "".join(text for text, _, _ in made), "".join(kind for _, kind, _ in made)
        given = Word(value, bare.replace(UNKNOWN, "\0"), UNKNOWN in bare, word.quoted, [part[:2] for part in made],
                     word.texts, [at for at, part in enumerate(made) if part[1] == UNKNOWN and part[2]], word.raw)
        given.open, given.built = given.built, True
        given.known, given.whole, given.choice = word.known, word.whole, choice
        found.append(given)
    return found


class Source:
    """One place of a call that gives the variable name a value. adds is true for +=. listed is true for a word in which
    bash expands the braces, and divided for one that it splits too, in the list of a loop."""

    def __init__(self, name, parts, splits, adds=False, listed=False, divided=False):
        self.name, self.parts, self.splits, self.adds = name, parts, splits, adds
        self.listed, self.divided = listed, divided
        self.used = used_names(parts, False, True)
        self.names = {name for name, _ in self.used} | ({name} if adds else set())

    def texts(self, values):
        """Return the texts that the place gives with values, and None for one that is not known."""
        found = []
        size = sum(len(text) for text, _ in self.parts)
        for choice in choices(self.used, values):
            spend(size * PAIR)
            parts = give_parts(self.parts, self.splits, choice)
            for made in split_parts(parts) if self.divided else [parts]:
                chars = [(char, kind not in ("\0", UNKNOWN))
                         for text, kind, _ in made for char in (text if kind != UNKNOWN else UNKNOWN)]
                for word in brace_words(chars) if self.listed else [chars]:
                    text = "".join(char for char, _ in word)
                    spend(len(text) // STEP_SIZE)
                    found.append(None if GLOB.search(text) else text)
        return found


def sources(commands):
    """Yield each Source of commands, in the order of the call."""
    for command in commands:
        for name, text in command.sets:
            yield Source(name, *behind_parts(text))
        if command.loop:
            for word in command.written[1:]:
                yield Source(command.loop, word.parts, word.splits, False, True, True)
        named = [w for words, _ in unwrap(command.written) if words and name_of(words[0]) in SETTERS for w in words[1:]]
        for word in command.assigned + named:
            match = ASSIGNMENT_WORD.match(word.value)
            if match and match[2]:
                yield Source(match[1], [(match[2], UNKNOWN)], ())
            elif match:
                value = option_word(word, match.end())
                yield Source(match[1], value.parts, value.splits, bool(match[3]), word not in command.assigned)


def variable_values(commands, start):
    """Return the values that each variable can have at a place of commands, with None for one that is not known. start has
    the values before the call. Each variable comes behind the ones that its values need. The places of variables that need
    each other, as in x+=y, count one time in the order of the call, first those that need none of these variables."""
    places, found = {}, {name: list(values) for name, values in start.items()}
    for number, source in enumerate(sources(commands)):
        places.setdefault(source.name, []).append((number, source))
    if len(places) > MAX_VALUES:
        raise too_many_values()
    needs = {name: {n for _, source in group for n in source.names if n in places} for name, group in places.items()}
    groups = {}
    for name in places:
        reached, left = {name}, [name]
        while left:
            more = needs[left.pop()] - reached
            reached |= more
            left += more
        groups.setdefault(frozenset(reached), []).append(name)
    total = sum(len(found.get(name, ())) for name in places)
    # A variable reaches more names than each one that it needs.
    for _, names in sorted(groups.items(), key=lambda group: len(group[0])):
        group = [place for name in names for place in places[name]]
        for number, source in sorted(group, key=lambda place: (not place[1].names.isdisjoint(names), place[0])):
            values = found.setdefault(source.name, [])
            texts = source.texts(found)
            if source.adds:
                first = [""] if source.name not in start and number == places[source.name][0][0] else []
                texts = ((UNKNOWN if a is None else a) + (UNKNOWN if b is None else b)
                         for a, b in itertools.product(first + values, texts))
            for text in texts:
                text = None if text and not text.strip(UNKNOWN) else text
                spend(len(values) * LOOK)
                if text not in values:
                    values.append(text)
                    total += 1
                if total > MAX_VALUES:
                    raise too_many_values()
    return found


def words_before(command, program):
    """Return the words of command before its word program. A find reads them again for each program behind -exec."""
    before = list(itertools.takewhile(lambda w: w is not program, command.words))
    Work.done += len(before) * PAIR
    return before


def words_of(command):
    """Return each word of command, as the call has it."""
    return command.written + command.assigned + [word for _, word in command.redirects]


def given_command(command, written, choice, names):
    """Return command with the values of choice in its words, which are those of written. names has the variables that
    each word uses, by its id."""
    given = copy.copy(command)
    given.words = []
    for at, word in enumerate(written):
        words = give(word, choice, names[id(word)])
        if at and words == [word]:
            words = [] if command.loop else split_words(word)
        given.words += words
    given.assigned = [part for word in command.assigned for part in give(word, choice, names[id(word)], False)]
    given.redirects = [(op, made) for op, word in command.redirects for made in give(word, choice, names[id(word)], False)]
    words = given.words + given.assigned + [word for _, word in given.redirects]
    spend(len(words) * WORD + sum(len(word.value) for word in words) // STEP_SIZE)
    return given


def given_readings(commands, start, values, again=False):
    """Yield commands with the values of their variables in place, one time for each choice of values, the variable_values
    of commands and start. A call that uses no known value has no given reading, but one with again."""
    # For a text that git runs, start has the values of the whole call.
    sets_home = values.get("HOME") != [home()]
    used = {id(word): used_names(word.parts, True, sets_home)
            for command in commands for word in words_of(command)}
    # A text gets the ~ of a value too.
    tildes = {(name, asks) for name, found in values.items() if sets_home and any(TEXT_HOME.search(value or "") for value in found)
              for asks in (False, True)}
    for found in used.values():
        if found & tildes:
            found.add(("HOME", False))
    names = {word: {name for name, _ in found} for word, found in used.items()}
    # The reading as written has the words of a loop that use no variable, and a list can be long.
    written = {id(command): command.written[:1] + [w for w in command.written[1:] if names[id(w)] or not command.loop]
               for command in commands}
    for choice in choices(set().union(*used.values()), values):
        if not choice:
            if again:
                yield commands
            return
        given = {id(command): given_command(command, written[id(command)], choice, names) for command in commands}
        for command in given.values():
            command.readers = [given.get(id(reader), reader) for reader in command.readers]
        yield list(given.values())


# The advice of a refusal: of a rule that refuses a value, and of a call past a limit.
FROM_VALUE = ("A variable of the call gives this. Put the variable in double quotes, and give each other value a name of its own, "
              "or write the text out")
FROM_LIMIT = ("The guard judges the call one time for each choice of the values of its variables, and a variable that gets its value "
              "from another one multiplies the choices. Write the text at its place, as in `\"old/$w\"`, or split the call into "
              "smaller ones")


def check_values(call, start):
    """Judge each given reading of call. start is as in variable_values."""
    values = variable_values(call.commands, start)
    for reading in given_readings(call.commands, start, values, call.runs_texts):
        Call(reading, call.cwd, call.record, values).check()
        spend(0)


class Call:
    """One Bash or Monitor call, and what its rules read. values has the values of its variables in a given reading, and
    is None in the reading as written. runs_texts is true when git runs a text of the call: its given readings count only
    in a given reading of the call, so that a refusal as written keeps its rule."""

    def __init__(self, commands, cwd, record, values=None):
        self.commands, self.cwd, self.record = commands, cwd, record
        self.values, self.runs_texts = values, False
        self.top = [c for c in commands if not c.scope]
        self.readings = {id(c): unwrap(c.words) for c in commands}
        self.cd_scopes = [c.scope for c in commands if c.scope and self.cd_words(c)]
        # The place of the first cd of the call that is not in a subshell. A
        # command of a subshell that follows it runs in the folder of the cd.
        self.cd_top = next((i for i, c in enumerate(commands) if not c.scope and self.cd_words(c)), len(commands))
        self.git_dirs = git_dirs(w for c in commands for w in c.assigned + c.words)
        # The cd commands of each subshell with their places, and the place of each command (see cds_before).
        self.cds, self.numbers = {}, {}
        for number, command in enumerate(commands):
            self.numbers[id(command)] = number
            if self.cd_words(command):
                self.cds.setdefault(command.scope, []).append((number, self.cd_words(command)))
        # The folders of each command (see folders and cd_folders), and the texts of each cd.
        self.places, self.cd_places, self.texts = {}, {}, {}
        self.xargs = any("xargs" in wrappers for c in commands for _, wrappers in self.readings[id(c)])

    @functools.cached_property
    def filed(self):
        return filed_commands(self.commands)

    @functools.cached_property
    def globs_change(self):
        return changes_globs(self.commands, self.readings)

    def cd_words(self, command):
        return next((words for words, _ in self.readings[id(command)] if words and words[0].value in CD), None)

    def cds_before(self, command):
        """Return the words of each cd before command in its subshell, or in one that
        holds it, in the order of the call."""
        held = [cd for end in range(1, len(command.scope) + 1) for cd in self.cds.get(command.scope[:end], ())]
        return [words for number, words in sorted(held, key=lambda cd: cd[0]) if number < self.numbers[id(command)]]

    def cd_texts(self, words):
        """Return each word behind the first one of words, those of a cd, with its patterns."""
        if id(words) not in self.texts:
            self.texts[id(words)] = [(word, patterns(word)) for word in words[1:]]
        return self.texts[id(words)]

    def folders(self, command):
        """Return the patterns of the folders where the words of command can start:
        those of cd_folders, and those of its options (see option_folders)."""
        if id(command) not in self.places:
            found = self.cd_folders(command)
            self.places[id(command)] = found + option_folders(command.words, found)
        return self.places[id(command)]

    def cd_folders(self, command):
        """Return the patterns of the folders where command can run: the folder of
        the shell, and each one that a cd before it in the same subshell names."""
        if id(command) not in self.cd_places:
            found = [literal(self.cwd)]
            for words in self.cds_before(command):
                found += [os.path.join(found[-1], text) for _, texts in self.cd_texts(words) for text in texts
                          if not text.startswith("-")]
            Work.done += len(found) * PAIR
            self.cd_places[id(command)] = found
        return self.cd_places[id(command)]

    def write_folders(self, command):
        """Return the folders of cd_folders that a text or the files of the system
        name, for the rule protected."""
        return [path for text in self.cd_folders(command) if UNKNOWN not in text for path in files(text)]

    def check(self):
        for command in self.commands:
            if not command.scope and len(self.top) > 1 and self.cd_words(command):
                raise Refusal("cd", "run `cd` as the only command of its call, or run one command in "
                              "another folder with a subshell: `(cd '<folder>' && <command>)`")
            if not command.scope and any(is_environ(os.path.join(self.cwd, text, "environ"))
                                         for word in self.cd_words(command) or [] for text in patterns(word)):
                raise secret_refusal()
            for words, wrappers in self.readings[id(command)]:
                wrapper = command.words[:len(command.words) - len(words)]
                check_session(command.assigned + wrapper, words, wrappers)
                if wrapper:
                    # The word after an option can be its value, also when a reading takes it as the program.
                    check_secret_words(wrapper + words[:1], self.folders(command))
                    check_git_words(wrapper + words[:1], self.folders(command))
                self.program(command, words, wrappers)
            for op, target in command.redirects:
                if writes_file(op, target):
                    check_write([target], self.write_folders(command))
                    check_git_words([target], self.folders(command))
                if op in ("<", "<>"):
                    check_secret_words([target], self.folders(command))

    def program(self, command, words, wrappers, in_find=False):
        """Apply the rules to one program. in_find is true for a program behind
        -exec of find, whose start folders are literal and not broad when the
        program removes files."""
        if dumps_environment(command, words, wrappers) and id(command) in self.filed:
            raise Refusal("environment", "do not write the whole environment of the session into a file: it can hold a "
                          "secret. Name the variables, as in `printenv HOME PATH > <file>`. For the names alone, use "
                          "`compgen -e > <file>`")
        Work.done += 1
        if not words:
            return
        if words[0].built:
            raise shell_refusal()
        name, args = name_of(words[0]), words[1:]
        check_secret_read(name, args, self.folders(command))
        self.git_settings(command, words)
        if name in SHELLS:
            check_shell(args, self.cwd)
        elif name in ("source", "."):
            check_source(args, self.cwd)
        elif name == "eval":
            raise shell_refusal()
        elif name == "git":
            self.git(command, args, wrappers or command.assigned or in_find)
            check_git_texts(self, command, args)
        elif name == "gh":
            check_gh(args, wrappers)
        elif name.startswith("git-") and GIT_CLASS:
            raise Refusal("git-form", "run git as `git <subcommand>`, not as `%s`" % name)
        elif name == "find":
            self.find(command, words[0], args)
        elif name in ("sed", "gsed"):
            check_sed(args)
            printed = printed_files(args)
            if printed is not None:
                check_task_read(command, printed, self.cwd)
        elif name == "cat" and not in_find:
            check_task_read(command, check_cat(command, args), self.cwd)
        elif name == "tee":
            check_write(options_of(args, "")[2], self.write_folders(command))
        elif name in FILE_WRITERS:
            check_file_writer(name, args, self.write_folders(command))
        for paths in destructive_paths(name, args):
            if paths == ALWAYS or "xargs" in wrappers or any(broad(p) for p in paths if not (in_find and p.value == "{}")):
                raise destructive_refusal(name)
        for removed in removed_words(name, args):
            if name == "rm":
                removed = [unguarded(w) for w in removed]
                if recursive(args):
                    check_recursive(args, removed, in_find or "xargs" in wrappers, self.globs_change)
            for word in args:
                if joins_name(word.whole):
                    raise removal_refusal("the guard cannot know the path '%s': bash expands braces before variables, so "
                                          "$D{a,b} is $Da and $Db. End the name first, as in `\"$D\"{a,b}`" % shown(word.whole))
            if "xargs" in wrappers:
                raise removal_refusal("xargs gives the paths when it runs")
            folder = self.removal_folder(command, words[0])
            removed = [w for w in removed if not (in_find and w.value == "{}")]
            if name == "tar":
                # An option for the folder counts for the names after it.
                before = args[:next((at for at, _ in folder_options(args)), len(args))]
                check_removal(name, [w for w in removed if w in before], folder)
                removed, folder = [w for w in removed if w not in before], last_folder(args, folder)
            check_removal(name, removed, folder)
        if name == "tar" and any(w.value.startswith("TAR_OPTIONS=") for c in self.commands for w in c.assigned + c.words):
            raise removal_refusal("TAR_OPTIONS can give tar an option that removes files")

    def removal_folder(self, command, program):
        """Return the folder where the word program of command starts: the one of
        the last cd before it in its subshell, or UNKNOWN."""
        folder = literal(self.cwd)
        for cd in self.cds_before(command):
            found = [text for word, texts in self.cd_texts(cd) if not word.value.startswith("-") for text in texts]
            known = cd[0].value == "cd" and len(found) == 1 and found[0] != "-"
            folder = path_below(folder, found[0]) if known else UNKNOWN
        return last_folder(words_before(command, program), folder)

    def git_settings(self, command, words):
        """Refuse a program that writes a git config or a hook: a git command that
        writes one, also in the words or the quoted text of a program that does not
        only read, and such a program that names one."""
        name, args, folders = name_of(words[0]), words[1:], self.folders(command)
        start = last_folder(words_before(command, words[0]), self.cd_folders(command)[-1])
        check_git_commands(words[:1], args, start, self.git_dirs)
        # awk writes a file only with a library such as inplace.
        if name in ONLY_READ and not (name == "awk" and any(w.value.startswith(("-i", "--i")) for w in args)):
            return
        if name in FILE_WRITERS:
            for _, _, destinations, sources in copies(name, args):
                check_git_words(destinations + sources * (name == "mv"), folders)
            return
        runs, named = git_words(args) if name == "git" else (args, args)
        check_git_words(named, folders)
        check_git_commands(runs, [], start, self.git_dirs, name == "git")
        texts = [] if OTHER_TEXTS.fullmatch(name) else [part for word in runs for part in text_commands(word)]
        dirs = self.git_dirs + git_dirs(word for part in texts for word in part)
        places = {}
        for part in texts:
            if part[0].value in CD and len(part) > 1:
                start = paths_in(start, part[-1:])[-1]
            places.setdefault(start, []).extend(part)
            check_git_commands(part, [], start, dirs, name == "git")
        for folder, part in places.items():
            check_git_words(part, folders + [folder])

    def find(self, command, program, args):
        """Apply the rules to the find of command whose word is program."""
        i, follows = 0, False
        while i < len(args) and re.fullmatch(r"-[HLP]|-D|-O\d*", args[i].value):
            follows = follows or args[i].value in ("-H", "-L")
            i += 2 if args[i].value == "-D" else 1
        starts = []
        while i < len(args) and not args[i].value.startswith("-") and args[i].value not in ("(", ")", "!", ","):
            starts.append(args[i])
            i += 1
        rest = args[i:]
        values = [w.value for w in rest]
        safe = bool(starts) and not follows and "-follow" not in values and not any(broad(w) for w in starts)
        executes = {"-exec", "-execdir", "-ok", "-okdir"}
        if (self.xargs or executes & set(values)) and finds_secret(rest):
            check_secret_folders(starts, self.folders(command))
        writes = any(v == "-delete" or v.startswith(("-fprint", "-fls")) for v in values)
        takes = "-delete" in values
        at = 0
        while at < len(values):
            if values[at] in executes:
                end = at + 1
                while end < len(values) and values[end] != ";" and values[end - 1:end + 1] != ["{}", "+"]:
                    end += 1
                for words, wrappers in unwrap(rest[at + 1:end]):
                    removes = words and (name_of(words[0]) == "rm"
                                         or any(True for _ in destructive_paths(name_of(words[0]), words[1:])))
                    if removes and not safe:
                        raise destructive_refusal("find")
                    takes = takes or bool(words) and any(True for _ in removed_words(name_of(words[0]), words[1:]))
                    check_session(rest[at + 1:end - len(words)], words, wrappers)
                    writes = writes or bool(words) and name_of(words[0]) not in ONLY_READ
                    self.program(command, words, wrappers, in_find=True)
                at = end
            at += 1
        if "-delete" in values and not safe:
            raise destructive_refusal("find")
        if takes:
            check_removal("find", starts or [plain_word(".")], self.removal_folder(command, program))
        if writes:
            check_git_words(args, self.folders(command))

    def git(self, command, args, wrapped):
        """Apply the git rules of a member with a git class."""
        if not GIT_CLASS:
            return
        if self.commands.index(command) > self.cd_top or any(command.scope[:len(s)] == s for s in self.cd_scopes):
            raise Refusal("cd", "do not run git in a subshell that changes its folder. Run `cd '<folder>'` "
                          "alone, then run git")
        # The reading that takes no word judges: an option that no table lists
        # is refused as an option of git, so a second reading cannot change it.
        options, subcommand, rest = git_parts(args)[0]
        options = [w for w in options if w.value != "--no-pager"]
        other = self.other_repository(options)
        if wrapped or options and not other or subcommand and subcommand.built:
            raise Refusal("git-form", "run git as `git [--no-pager] <subcommand>`, as the first word of its "
                          "command. To use another folder, run `cd '<folder>'` alone first")
        name = subcommand.value if subcommand else ""
        history(name, rest)
        if other:
            check_git(name, rest, options[1].value)
        if other or name == "rev-parse" and [w.value for w in rest] == ["--show-toplevel"]:
            return
        if not folder_allows(self.cwd):
            raise Refusal("git-folder", "this member does not run git in '%s'. Run `cd '<folder of your work>'` "
                          "alone, then run git" % self.cwd)
        if self.record:
            target = mask(str(self.record.get("target") or ""))
            want = "not in '%s'" % target if target else "and the guard cannot know the folder of that cd"
            raise Refusal("cd", "the shell is in '%s', %s, the target of your last cd. Run `cd '%s'` alone to "
                          "work here, or run the cd that you want with a literal folder, alone"
                          % (self.cwd, want, self.cwd))
        check_git(name, rest, self.cwd)

    def other_repository(self, options):
        """Report whether options are the -C form of a coordinator for another
        repository."""
        if GIT_CLASS != COORDINATOR or len(options) != 2 or options[0].value != "-C":
            return False
        folder = options[1]
        return not folder.built and folder.value.startswith("/") and common_dir(folder.value) != common_dir(ROOT)


def history(subcommand, args):
    """Refuse the git commands that change shared history or the shared
    stash."""
    if subcommand == "stash":
        raise Refusal("git-stash", "do not run `git stash`: all worktrees share one stash. Make a commit for "
                      "work that you put aside")
    if subcommand == "push":
        if GIT_CLASS != COORDINATOR:
            raise Refusal("git-push", "only the lead pushes. Commit, and tell the lead")
        if forced_push(args):
            raise Refusal("git-force", "do not force a push. Fetch, rebase and push again")
        why = removing_push(args)
        if why:
            raise Refusal("git-force", why + ". Name the branch to push, as in `git push origin <branch>`. Ask the user "
                          "to remove a remote branch")
    if subcommand == "branch" and forced_delete(args):
        raise Refusal("git-force", "do not force the delete of a branch. Use `git branch -d`, and ask the user "
                      "when git refuses")


# What worktrees share, and the changes that no commit has.

# The git commands that change neither a ref that other worktrees share nor a
# file that no commit has, in each form.
GIT_FREE = """add am annotate apply archive backfill bisect blame bugreport bundle cat-file check-attr check-ignore
check-mailmap check-ref-format cherry cherry-pick clone column commit commit-graph commit-tree config count-objects
describe diagnose diff diff-files diff-index diff-pairs diff-tree fast-export fmt-merge-msg for-each-ref format-patch
fsck get-tar-commit-id grep hash-object help index-pack init init-db interpret-trailers last-modified log ls-files
ls-remote ls-tree merge merge-base merge-file merge-tree mktag mktree mv name-rev pack-objects pack-redundant patch-id
push range-diff remote repo request-pull rerere rev-list rev-parse revert shortlog show show-branch show-index show-ref
stash status stripspace unpack-file unpack-objects update-index var verify-commit verify-pack verify-tag version
whatchanged write-tree --version --help -v -h""".split()
# The commands that can change what worktrees share in each form, and that reach
# no other repository.
GIT_SHARING = """update-ref gc prune prune-packed repack maintenance pack-refs filter-branch fast-import replay
update-server-info fetch-pack receive-pack mailinfo mailsplit""".split()
# The first words of a command that change nothing shared.
GIT_READS = {
    "multi-pack-index": ("verify",),
    "notes": ("", "get-ref", "list", "show"),
    "refs": ("exists", "list", "verify"),
}
# The commands that some options turn into one that shares or discards: the
# short and the long options that take a value, and the options that take none.
GIT_OPTIONS = {
    "branch": READERS["git branch"][:2] + ((
        "adlrvqfDmMcCi", ("all", "list", "remotes", "verbose", "quiet", "show-current", "contains", "no-contains", "merged",
                          "no-merged", "delete", "force", "move", "copy", "no-track", "track", "ignore-case", "column",
                          "no-column", "abbrev", "no-abbrev", "color", "no-color")),),
    "checkout": ("bB", ("orphan", "conflict", "pathspec-from-file"), (
        "fqlmtdp23", ("quiet", "force", "detach", "ours", "theirs", "merge", "patch", "track", "no-track", "progress",
                      "no-progress", "guess", "no-guess", "overwrite-ignore", "no-overwrite-ignore", "recurse-submodules",
                      "ignore-other-worktrees", "overlay", "no-overlay"))),
    "checkout-index": ("", ("prefix", "stage"), ("fanquz", ("force",))),
    "clean": READERS["git clean"],
    "fetch": ("jo", ("depth", "deepen", "shallow-since", "shallow-exclude", "refmap", "server-option", "upload-pack",
                     "jobs", "negotiation-tip", "filter"), (
        "aftnpPqkuv46", ("all", "append", "atomic", "force", "tags", "no-tags", "prune", "prune-tags", "quiet", "keep",
                         "verbose", "dry-run", "multiple", "progress", "update-head-ok", "unshallow", "porcelain",
                         "stdin", "set-upstream"))),
    "push": READERS["git push"],
    "read-tree": ("", ("prefix", "index-output", "exclude-per-directory"), NO_FLAGS),
    "rebase": ("xsXC", ("exec", "onto", "strategy", "strategy-option", "whitespace", "empty"), (
        "fqvnimrSk", ("continue", "skip", "abort", "quit", "edit-todo", "show-current-patch", "interactive", "autosquash",
                      "no-autosquash", "autostash", "no-autostash", "quiet", "verbose", "merge", "keep-base", "root",
                      "force-rebase", "no-ff", "signoff", "update-refs", "rebase-merges", "stat", "no-stat",
                      "committer-date-is-author-date", "reset-author-date", "ignore-date", "gpg-sign", "fork-point",
                      "no-fork-point"))),
    "reset": ("U", ("pathspec-from-file", "unified", "inter-hunk-context"), (
        "qpN", ("quiet", "no-quiet", "soft", "mixed", "hard", "merge", "keep", "patch", "no-refresh", "refresh",
                "intent-to-add"))),
    "restore": ("sU", ("source", "conflict", "pathspec-from-file", "unified", "inter-hunk-context"), (
        "SWqpm23", ("staged", "worktree", "quiet", "patch", "merge", "ours", "theirs", "progress", "no-progress",
                    "overlay", "no-overlay", "ignore-unmerged"))),
    "rm": ("", ("pathspec-from-file",), ("fnrq", ("force", "dry-run", "cached", "ignore-unmatch", "quiet", "sparse"))),
    "switch": ("cC", ("create", "force-create", "orphan", "conflict"), (
        "dfmqt", ("detach", "force", "discard-changes", "merge", "quiet", "track", "no-track", "guess", "no-guess",
                  "progress", "no-progress", "ignore-other-worktrees", "recurse-submodules"))),
    "tag": ("mFu", ("message", "file", "local-user", "sort", "format", "cleanup", "points-at", "trailer"), (
        "adflsvni", ("annotate", "sign", "no-sign", "delete", "force", "list", "verify", "contains", "no-contains",
                     "merged", "no-merged", "column", "no-column", "ignore-case", "create-reflog", "color", "omit-empty",
                     "edit"))),
    "worktree": ("bB", ("reason", "expire"), (
        "dfqvz", ("detach", "force", "quiet", "verbose", "porcelain", "no-track", "track", "lock", "checkout",
                  "no-checkout", "orphan", "dry-run", "guess-remote", "relative-paths"))),
}
GIT_OPTIONS["pull"] = ("josX",) + GIT_OPTIONS["fetch"][1:]
# The other commands that share nothing: no command, and two that discards reads by their words.
GIT_FILES = ("", "sparse-checkout", "submodule")


def shares_by_words(name, args):
    """Report whether the git command name, whose words decide, changes what
    worktrees share, or None for each other command."""
    values = [w.value for w in args]
    words = [v for v in values if not v.startswith("-")]
    if name in GIT_READS:
        return (words + [""])[0] not in GIT_READS[name]
    if name == "reflog":
        return words[:1] in (["delete"], ["drop"], ["expire"], ["write"])
    if name == "symbolic-ref":
        return len(words) != 1 or any(long_option(v, "delete") or re.match("-[a-z]*[dm]", v) for v in values)
    if name == "replace":
        return bool(words) and values[0] not in ("-l", "--list") or any(
            re.match("-[a-z]*[deg]|--[cdeg]", v) for v in values)
    return None


def shares_by_options(name, args, folder):
    """Report whether a reading of the options of the git command name changes what
    worktrees share, other than the branch of the worktree at folder."""
    for short, long, other, given in option_readings(args, *GIT_OPTIONS[name]):
        if name == "branch":
            shares = has(short, long, "mMCf", "force", "move")
        elif name == "tag":
            shares = has(short, long, "df", "delete", "force")
        elif name == "checkout":
            shares = "B" in short
        elif name == "switch":
            shares = has(short, long, "C", "force-create")
        elif name in ("fetch", "pull"):
            shares = (any(w.built or re.search(":.", w.value) for w in other[1:]) or values_of(given, "", "refmap")
                      or has(short, long, "Pf", "force", "stdin")
                      # --prune is the start of --prune-tags, and an option of its own.
                      or any(long_option(v, "prune-tags") and len(v) > len("--prune") for v in long))
        elif name == "rebase":
            # The branch of the task is the one of this worktree, also while none is checked out.
            branches = other[0 if any(long_option(v, "root") for v in long) else 1:]
            shares = (any(long_option(v, "update-refs") for v in long)
                      or any(not own_worktree(folder) or w.value != "task/" + work_parts(real(folder))[0]
                             for w in branches))
        elif name == "worktree":
            kind = other[0].value if other else ""
            shares = kind != "list" and (GIT_CLASS != COORDINATOR or kind not in ("add", "prune", "remove")
                                         or has(short, long, "Bf", "force"))
        else:
            shares = False
        if shares:
            return True
    return False


def discards(name, args, cwd):
    """Report whether the git command name can throw away a file, or a change of a
    file, that no commit has."""
    values = [w.value for w in args]
    if name == "sparse-checkout":
        return values[:1] != ["list"]
    if name == "submodule":
        words = [v for v in values if not v.startswith("-")]
        return words[:1] == ["deinit"] or words[:1] == ["update"] and any(
            v == "-f" or long_option(v, "force", "checkout") for v in values)
    for short, long, other, given in option_readings(args, *GIT_OPTIONS[name]) if name in GIT_OPTIONS else []:
        if name == "reset":
            loses = has(short, long, "", "hard", "merge")
        elif name == "restore":
            loses = has(short, long, "W", "worktree") or not has(short, long, "S", "staged")
        elif name == "clean":
            loses = not has(short, long, "n", "dry-run")
        elif name == "rm":
            loses = not has(short, long, "n", "dry-run", "cached")
        elif name == "read-tree":
            loses = has(short, long, "u", "reset")
        elif name == "checkout-index":
            loses = has(short, long, "f", "force") and not values_of(given, "", "prefix")
        elif name == "switch":
            loses = has(short, long, "f", "force", "discard-changes")
        elif name == "checkout":
            makes = has(short, long, "bB", "orphan")
            paths = len(other) > 1 or any(w.built or GLOB.search(w.value) or w.value.startswith(":")
                                          or os.path.lexists(os.path.join(cwd, w.value)) for w in other)
            loses = ("--" in values or paths and not makes
                     or has(short, long, "pf", "force", "ours", "theirs", "patch", "pathspec-from-file"))
        else:
            loses = False
        if loses:
            return True
    return False


# The options of git filter-branch that take a command.
GIT_FILTERS = ("setup", "env-filter", "tree-filter", "index-filter", "parent-filter", "msg-filter",
               "commit-filter", "tag-name-filter")
# The options whose value git runs: a short one and the long ones.
GIT_RUN_OPTIONS = {
    "archive": ("", ("exec",)),
    "clone": ("u", ("upload-pack",)),
    "difftool": ("x", ("extcmd",)),
    "fetch": ("", ("upload-pack",)),
    "fetch-pack": ("", ("upload-pack", "exec")),
    "filter-branch": ("", GIT_FILTERS),
    "ls-remote": ("", ("upload-pack", "exec")),
    "pull": ("", ("upload-pack",)),
    "push": ("", ("receive-pack", "exec")),
    "rebase": ("x", ("exec",)),
    "send-pack": ("", ("receive-pack", "exec")),
}
# The commands that run the words after a first word of them.
GIT_RUNNERS = {"bisect": "run", "submodule": "foreach"}


def git_texts(name, args):
    """Yield each command that the git command name runs from its own arguments: a
    word with the text of a shell command, or a list of words."""
    if name in GIT_RUNNERS:
        words = list(itertools.dropwhile(lambda w: w.value.startswith("-"), args))
        if words and words[0].value == GIT_RUNNERS[name]:
            # The options of git submodule foreach.
            words = list(itertools.dropwhile(lambda w: w.value in ("--recursive", "--quiet", "-q", "--"), words[1:]))
            yield from words if len(words) == 1 else [words]
    elif name == "grep":
        for word in args:
            match = re.match("-[a-zA-Z0-9]*?O(?=.)|--op[a-z-]*=", word.value)
            if match:
                yield option_word(word, match.end())
    elif name in GIT_RUN_OPTIONS:
        letter, names = GIT_RUN_OPTIONS[name]
        for _, _, _, given in option_readings(args, *GIT_OPTIONS.get(name, (letter, names, NO_FLAGS))):
            yield from values_of(given, letter, *names)


def check_git_texts(call, git, args):
    """Judge each command that the command git of call runs from its arguments args as
    a call of its own, in a shell in the top folder of the worktree. Many readings of
    the options can give one text, and a text can hold another one, so each text
    counts one time. The outputs of git are those of the text."""
    found = {}
    for _, subcommand, rest in git_parts(args):
        name = subcommand.value if subcommand else ""
        for text in git_texts(name, rest):
            found[tuple(w.value for w in text) if isinstance(text, list) else text.value] = name, text
    for name, text in found.values():
        if isinstance(text, list):
            commands = [Command((0,), text)]
        else:
            commands = parse(text.value, text.texts, (0,))
        for command in commands:
            # git gives a filter its input.
            command.fed = command.fed or name == "filter-branch"
            command.filed = command.filed or id(git) in call.filed
            command.strays = command.strays or any(c.strays for c in call.commands)
        inner = Call(commands, repository_top(call.cwd) or call.cwd, None)
        inner.check()
        call.runs_texts = True
        if call.values is not None:
            check_values(inner, call.values)


def check_git(name, args, folder):
    """Refuse a git command in folder that changes what other worktrees share, or
    that throws away changes outside an own worktree. A throwaway repository is
    free of both, for a command that acts on that repository."""
    who = "the user" if GIT_CLASS == COORDINATOR else "the lead"
    known = name in GIT_FREE or name in GIT_FILES or name in GIT_OPTIONS
    shares = shares_by_words(name, args)
    if shares is None and not known and name not in GIT_SHARING:
        raise Refusal("git-shared", "the guard does not know `git %s`, so it can change what all worktrees share. Write an "
                      "alias out in full, and ask %s for another command" % (name, who))
    if throwaway(folder):
        return
    if shares or name in GIT_SHARING or name in GIT_OPTIONS and shares_by_options(name, args, folder):
        raise Refusal("git-shared", "this form of `git %s` can change refs or files that all worktrees of the repository "
                      "share. Work on the branch of your task, and ask %s for a change of another ref or worktree" % (name, who))
    if discards(name, args, folder) and not own_worktree(folder):
        raise Refusal("git-discard", "this form of `git %s` can throw away changes that no commit has, and '%s' is not a "
                      "worktree of a task with a brief for you. Ask %s" % (name, folder, who))


# gh.

# The commands of gh that only read, and pr create, by their group.
GH_READS = {
    "auth": ("status",),
    "issue": ("list", "ls", "view", "status"),
    "pr": ("list", "ls", "view", "status", "diff", "checks", "create", "new"),
    "release": ("list", "ls", "view"),
    "repo": ("list", "ls", "view"),
    "run": ("list", "ls", "view", "watch"),
    "workflow": ("list", "ls", "view"),
}
# The options of gh api with a value that the rule reads or must not take for a
# path, and the short option with none (gh help reference of gh 2.95.0).
GH_API = ("XHfFqtp", ("method", "header", "jq"), ("i", ()))


def gh_help(values):
    """Report whether gh with the words values only prints a help text or its
    version. After an option, --help can be the value of the option."""
    return (values in (["--version"], ["version"]) or values[:1] == ["help"]
            or values[-1:] == ["--help"] and all(re.fullmatch("[a-z][a-z-]*", v) for v in values[:-1]))


def api_reads(args):
    """Report whether gh api with args sends a GET with no field."""
    for short, long, other, given in option_readings(args, *GH_API):
        headers = values_of(given, "H", "header")
        if (any(w.value.lstrip("=").upper() != "GET" for w in values_of(given, "X", "method"))
                or has(short, long, "fF", "field", "raw-field", "input")
                or any(w.built or "method-override" in w.value.lower() for w in headers)
                or any(w.built or "graphql" in w.value for w in other)):
            return False
    return not any(w.splits for w in args)


def gh_reads(args):
    """Report whether gh with args is on the list of the coordinator."""
    values = [w.value for w in args]
    if not values or values[0] == "search":
        return True
    if any(w.built for w in args[:2]):
        return False
    if values[0] == "api":
        return api_reads(args[1:])
    rest = args[1:]
    while rest and rest[0].value in ("-R", "--repo") or rest and rest[0].value.startswith("--repo="):
        if any(w.splits for w in rest[:2]):
            return False  # The value can hold the command.
        rest = rest[1 if "=" in rest[0].value else 2:]
    if not rest or rest[0].value not in GH_READS.get(values[0], ()):
        return False
    return values[0] != "auth" or not any(w.built or long_option(w.value, "show-token") or re.match("-[a-z]*t", w.value)
                                          for w in rest)


def check_gh(args, wrappers):
    """Refuse gh for a worktree member, and each form for a coordinator that is
    not on the list. gh acts with the login of the user."""
    if not GIT_CLASS or gh_help([w.value for w in args]):
        return
    if GIT_CLASS != COORDINATOR:
        raise Refusal("gh", "only the lead uses gh, because it has the login of the user. Ask the lead for what you "
                      "need from GitHub")
    if "xargs" in wrappers or not gh_reads(args):
        raise Refusal("gh", "the lead uses gh only to read runs, workflows, issues, pull requests, releases and "
                      "repositories, and for `gh pr create` when the user asks. Ask the user to run another command")


def check_call(tool, data, command):
    """Apply the rules to a Bash or Monitor call, and keep the record of a
    lone cd."""
    cwd = data.get("cwd")
    cwd = cwd if isinstance(cwd, str) else ""
    # A subagent has its own shell, so it neither reads nor writes the record.
    keeps = bool(GIT_CLASS and STATE and cwd and not data.get("agent_id"))
    record = read_record() if keeps else None
    if record and record.get("target") == real(cwd):
        drop(record_path())
        record = None
    Work.given = False
    call = Call(parse(command), cwd, record)
    call.check()
    Work.done, Work.given = 0, True
    start = {name: [os.environ[name]] for name in CONFIGS if os.environ.get(name)}
    try:
        check_values(call, dict(start, HOME=[home()]))
    except Refusal as refusal:
        raise Refusal(refusal.rule, "%s. %s" % (refusal, refusal.advice))
    background = data["tool_input"].get("run_in_background")
    if not keeps or tool != "Bash" or background:
        return
    top = call.top
    if len(top) == 1 and not top[0].background and call.cd_words(top[0]):
        target = cd_target(call.cd_words(top[0]), cwd)
        if target == real(cwd):
            drop(record_path())
        else:
            write_record(target)


class Judged:
    """The call that the guard judges, as its refusal names it: the tool, and the command or the path."""

    tool, text = "", ""


def deny(refusal):
    """Print and log the refusal of the call that the guard judges. It ends the time limit first, so that too_long adds
    no second answer."""
    signal.alarm(0)
    refuse(Judged.tool, refusal.rule, "%s: %s" % (refusal.rule, refusal), Judged.text)


# A call that no Python code can stop ends after this many seconds with exit status 1 and no answer. It is at most 5
# seconds behind the time limit, and far below the timeout of the settings entry, which lets the call pass.
LAST_END = TIME_LIMIT + 4


def too_long(*_):
    """Refuse the call at the time limit, and end the program here. An error in its place could be lost: the guard goes on
    behind some errors, and Python does behind an error in a __del__."""
    status = 1
    try:
        deny(unreadable("it takes too long to judge"))
        sys.stdout.flush()
        status = 0
    finally:
        os._exit(status)


def main():
    try:
        data = json.load(sys.stdin)
        tool = Judged.tool = data["tool_name"]
        tool_input = data.get("tool_input")
    except Exception:
        deny(Refusal("parse", "the guard cannot read the hook input"))
        return
    if tool not in SHELL_TOOLS and tool not in FILE_TOOLS and tool not in READ_TOOLS:
        return
    try:
        if not isinstance(tool_input, dict):
            raise unreadable("the call has no input")
        key = {**READ_TOOLS, **FILE_TOOLS}.get(tool, "command")
        text = tool_input.get(key, "" if tool == "Grep" else None)
        Judged.text = text if isinstance(text, str) else ""
        if tool in READ_TOOLS:
            if not isinstance(text, str):
                raise unreadable("the call has no path")
            path = os.path.join(str(data.get("cwd") or ""), os.path.expanduser(text))
            if is_secret(path) or tool == "Grep" and holds_secret(literal(path)):
                raise secret_refusal()
            return
        if tool in FILE_TOOLS:
            if not isinstance(text, str):
                raise unreadable("the call has no path")
            if protected(os.path.join(str(data.get("cwd") or ""), text)):
                refuse_protected()
            return
        if text is None and tool == "Monitor" and "ws" in tool_input:
            return
        if not isinstance(text, str):
            raise unreadable("the call has no command")
        check_call(tool, data, text)
    except Refusal as refusal:
        deny(refusal)


if __name__ == "__main__":
    # Python runs too_long only between two of its own steps, so never in one long call of C. The thread of faulthandler
    # needs no Python.
    faulthandler.dump_traceback_later(LAST_END, exit=True)
    signal.signal(signal.SIGALRM, too_long)
    main()
