

# The guard of one member: a PreToolUse hook for Bash, Monitor, Read, Grep,
# Edit, Write and NotebookEdit. It prints a deny decision or nothing, and never allows a
# call. The constants MEMBER, STATE, GIT_CLASS, ROOT, WORK, SESSION_DIR and
# START come before the shared part.
import fnmatch
import itertools
import math

FILE_TOOLS = {"Edit": "file_path", "Write": "file_path", "NotebookEdit": "notebook_path"}
READ_TOOLS = {"Read": "file_path", "Grep": "path"}
SHELL_TOOLS = ("Bash", "Monitor")

COORDINATOR = "coordinator"
CD = ("cd", "pushd", "popd")
SHELLS = ("sh", "bash", "zsh", "dash", "ksh")


class Refusal(Exception):
    def __init__(self, rule, why):
        super().__init__(why)
        self.rule = rule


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
ASSIGNMENT_WORD = re.compile(r"[A-Za-z_][A-Za-z0-9_]*(\[[^\]]*\])?\+?=")
FD = re.compile(r"(\d+|\{[A-Za-z_][A-Za-z0-9_]*\})(?=[<>])")
PARAMETER = re.compile(r"[A-Za-z_][A-Za-z0-9_]*|[0-9@*#?$!-]")
ESCAPE = re.compile(r"\\(x[0-9A-Fa-f]{1,2}|[0-7]{1,3}|.)", re.S)
ESCAPES = {"a": "\a", "b": "\b", "e": "\x1b", "E": "\x1b", "f": "\f", "n": "\n", "r": "\r", "t": "\t",
           "v": "\v", "\\": "\\", "'": "'", '"': '"', "?": "?"}


def unescape(match):
    code = match.group(1)
    if code[0] == "x" and len(code) > 1:
        return chr(int(code[1:], 16))
    if code[0] in "01234567":
        return chr(int(code, 8))
    return ESCAPES.get(code, "\\" + code)


class Word:
    """One word of a command.

    value is the text after quote removal, with each expansion as written.
    bare holds the unquoted characters, and a zero byte for a quoted one.
    built is true when a variable, a substitution, a glob or a brace
    expansion builds the word. parts holds the pieces of value, each with its
    character of bare, or with UNKNOWN for an expansion. texts holds the
    variables whose value the call shows (see set_texts).
    """

    def __init__(self, value, bare, expanded, quoted, parts, texts):
        self.value, self.bare, self.quoted = value, bare, quoted
        self.parts, self.texts = parts, texts
        glob = "*" in bare or "?" in bare or "]" in bare[bare.find("[") + 1:] and "[" in bare
        self.built = expanded or glob or bool(re.search(r"\{[^{}]*(,|\.\.)[^{}]*\}", bare))

    def keyword(self):
        return self.value if not self.quoted else None


class Command:
    """One simple command, and the redirections of a compound command.

    scope names the subshells and substitutions that hold it. fed is true when
    a pipe, or a redirection of a compound command around it, gives it input.
    hidden is true when it is part of a pipe or a substitution, or its output
    goes into a file. assigned holds the assignments before its first word.
    """

    def __init__(self, scope):
        self.scope, self.fed, self.background, self.hidden = scope, False, False, False
        self.words, self.redirects, self.assigned = [], [], []


class Parser:
    def __init__(self, text, commands, scopes, texts):
        self.text, self.pos, self.commands, self.scopes, self.texts = text, 0, commands, scopes, texts

    def inner(self, scope):
        return scope + (next(self.scopes),)

    def at(self, prefix):
        return self.text.startswith(prefix, self.pos)

    def next(self):
        return self.text[self.pos:self.pos + 1]

    def skip(self, newlines=False):
        """Skip blanks, continued lines and comments between two tokens."""
        while self.pos < len(self.text):
            if self.next() in (" ", "\t") or newlines and self.next() == "\n":
                self.pos += 1
            elif self.at("\\\n"):
                self.pos += 2
            elif self.next() == "#":
                end = self.text.find("\n", self.pos)
                self.pos = len(self.text) if end < 0 else end
            else:
                return

    def operator(self):
        """Return the operator here, or None. <( and >( start a word."""
        if self.at("<(") or self.at(">("):
            return None
        return next((op for op in OPERATORS if self.at(op)), None)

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

    def read_list(self, ends, scope):
        """Read commands up to one of ends, and return it. None is the end of
        the text."""
        pipe = False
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
            start = len(self.commands)
            closer = self.command(ends, scope)
            if closer:
                return closer
            if pipe:
                self.feed(start)
            self.skip()
            op = self.operator()
            if pipe or op in ("|", "|&"):
                self.hide(start)
            pipe = op in ("|", "|&")
            if pipe or op in ("&&", "||"):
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
                if keyword == "time":
                    self.skip()
                    if self.at("-p"):
                        self.pos += 2
                continue
            if keyword == "function":
                self.skip()
                self.word(scope)
                self.parentheses()
                continue
            if not self.simple(scope, first):
                return None

    def group(self, closer, scope, outer):
        """Read the list of a compound command and its redirections."""
        start = len(self.commands)
        self.read_list((closer,), scope)
        return self.redirections(start, outer)

    def redirections(self, first, scope):
        """Read the redirections after a compound command, which hold the
        commands from first on."""
        command = Command(scope)
        while self.redirect(command):
            pass
        if command.redirects:
            if any(op in READS for op, _ in command.redirects):
                self.feed(first)
            if command.hidden:
                self.hide(first)
            self.commands.append(command)
        return None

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
        if writes_file(op, target) and op != "<>" and (not fd or fd.group(1) == "1"):
            command.hidden = True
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
        command = Command(scope)
        if first:
            self.add(command, first)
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
            self.commands.append(command)
        return False

    def add(self, command, word):
        if not command.words and ASSIGNMENT_WORD.match(word.bare):
            command.assigned.append(word)
        else:
            command.words.append(word)

    def word(self, scope, arrays=False):
        """Read one word. With arrays, name=( starts an array."""
        value, kinds = [], []
        expanded = quoted = False
        start = self.pos
        while self.pos < len(self.text):
            here = self.pos
            char = self.next()
            if char in "<>" and self.text.startswith("(", self.pos + 1):
                self.pos += 2
                self.substitution((")",), scope)
            elif char == "(" and arrays and ASSIGNMENT_WORD.fullmatch("".join(kinds)):
                self.pos += 1
                self.array(scope)
            elif char in WORD_END:
                break
            elif char == "\\":
                escaped = self.text[self.pos + 1:self.pos + 2]
                self.pos += 2
                if escaped != "\n":
                    value.append(escaped)
                    kinds.append("\0")
                    quoted = True
                continue
            elif char in "'\"" or self.at("$'") or self.at('$"'):
                text = self.quoted(scope)
                kinds.append(UNKNOWN if text is None else "\0")
                if text is None:
                    expanded, text = True, self.text[here:self.pos]
                value.append(text)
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
            value.append(self.text[here:self.pos])
            kinds.append(UNKNOWN)
        if self.pos == start:
            raise unreadable("a word is missing")
        return Word("".join(value), "".join(kinds).replace(UNKNOWN, "\0"), expanded, quoted, list(zip(value, kinds)), self.texts)

    def quoted(self, scope):
        """Read '...', $'...', "..." or $"...". Return its text, or None when
        an expansion builds it."""
        if self.at("$'"):
            match = re.compile(r"\$'((?:\\.|[^\\'])*)'", re.S).match(self.text, self.pos)
            if not match:
                raise unreadable("a quote is open")
            self.pos = match.end()
            return ESCAPE.sub(unescape, match.group(1))
        if self.next() == "'":
            end = self.text.find("'", self.pos + 1)
            if end < 0:
                raise unreadable("a quote is open")
            text = self.text[self.pos + 1:end]
            self.pos = end + 1
            return text
        self.pos += 2 if self.next() == "$" else 1
        value, expanded = [], False
        while self.next() != '"':
            char = self.next()
            if not char:
                raise unreadable("a quote is open")
            if char == "\\" and self.text[self.pos + 1:self.pos + 2] in ("$", "`", '"', "\\", "\n"):
                value.append(self.text[self.pos + 1].replace("\n", ""))
                self.pos += 2
            elif char == "`":
                self.backquote(scope)
                expanded = True
            elif char == "$" and self.dollar(scope):
                expanded = True
            else:
                value.append(char)
                self.pos += 1
        self.pos += 1
        return None if expanded else "".join(value)

    def dollar(self, scope):
        """Read the expansion that starts with $. Return False for a plain $."""
        if self.at("$((") and self.arithmetic(self.pos + 3, scope):
            return True
        if self.at("$("):
            self.pos += 2
            self.substitution((")",), scope)
            return True
        if self.at("${"):
            self.pos += 2
            self.braces(scope)
            return True
        name = PARAMETER.match(self.text, self.pos + 1)
        if not name:
            return False
        self.pos = name.end()
        return True

    def nested(self, scope):
        """Read one quoted text or expansion inside another one. Return False
        when none is here."""
        if self.next() in ("'", '"'):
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
        before, commands = self.pos, len(self.commands)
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
                        return True
                    break
                depth -= 1
            self.pos += 1
        self.pos = before
        del self.commands[commands:]
        return False

    def braces(self, scope):
        while self.next() != "}":
            if not self.next():
                raise unreadable("${ is open")
            if not self.nested(scope):
                self.pos += 1
        self.pos += 1

    def backquote(self, scope):
        match = re.compile(r"`((?:\\.|[^\\`])*)`", re.S).match(self.text, self.pos)
        if not match:
            raise unreadable("a backquote is open")
        self.pos = match.end()
        text = re.sub(r"\\([`\\$])", r"\1", match.group(1))
        self.substitution((None,), scope, Parser(text, self.commands, self.scopes, self.texts))

    def array(self, scope):
        while True:
            self.skip(newlines=True)
            if self.next() == ")":
                self.pos += 1
                return
            self.word(scope)

    def loop_head(self, scope):
        """Read the variable of a for or select loop. The list after in is read
        as the arguments of a command called in, which no rule looks at. The
        head of an arithmetic for is read as an arithmetic command."""
        self.skip()
        if not self.at("(("):
            self.word(scope)

    def condition(self, scope):
        """Read [[ ]], whose operators are not commands or redirections."""
        while True:
            self.skip(newlines=True)
            if not self.next():
                raise unreadable("[[ is open")
            if self.operator():
                self.pos += len(self.operator())
            elif self.word(scope).keyword() == "]]":
                return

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


def parse(text):
    """Return the commands of a shell command text."""
    commands = []
    Parser(text, commands, itertools.count(1), {}).read_list((None,), ())
    set_texts(commands, text)
    return commands


# Folders.

def real(path):
    return os.path.realpath(path) if path else ""


def within(path, folder):
    return bool(folder) and (path == folder or path.startswith(folder.rstrip("/") + "/"))


def temporary_folders():
    return [real(f) for f in ("/tmp", "/private/tmp", os.environ.get("TMPDIR", ""))]


def home():
    return os.path.expanduser("~")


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
    if word.built or not word.value.startswith("/"):
        return True
    path = real(word.value)
    held = ["/", real(home()), real(ROOT), real(WORK)] + temporary_folders() + worktree_roots()
    return any(within(folder, path) for folder in held)


def work_parts(path):
    """Return the names of the folders from the work root down to the real
    path, or none when path is not in the work root."""
    if not within(path, real(WORK)):
        return []
    return os.path.relpath(path, real(WORK)).split(os.sep)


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


def common_dir(folder):
    """Return the git folder that the repository of folder shares with its
    worktrees, or None when folder is in no repository."""
    path = real(folder)
    while path:
        dot = os.path.join(path, ".git")
        if os.path.isdir(dot):
            return dot
        if os.path.isfile(dot):
            with open(dot, encoding="utf-8") as file:
                git_dir = os.path.join(path, file.read().partition("gitdir:")[2].strip())
            try:
                with open(os.path.join(git_dir, "commondir"), encoding="utf-8") as file:
                    return real(os.path.join(git_dir, file.read().strip()))
            except OSError:
                return real(git_dir)
        if path == os.path.dirname(path):
            return None
        path = os.path.dirname(path)
    return None


def protected(path):
    """Report whether no member can change the file at the absolute path."""
    path = real(path)
    if within(path, real(SESSION_DIR)):
        return True
    for variable in CONFIGS:
        config = os.environ.get(variable)
        if config and within(path, real(os.path.join(START, config))):
            return True
    # The Claude configs of all sessions of the team.
    if STATE and within(path, real(os.path.join(STATE, "claude"))):
        return True
    # The git config of the user, and the config and the hooks of each repository.
    if any(within(path, real(os.path.join(home(), name))) for name in (".gitconfig", ".config/git")):
        return True
    _, git, below = path.partition("/.git/")
    if git and (os.path.basename(below) in ("config", "config.worktree") or "hooks" in below.split("/")):
        return True
    folder, name = os.path.split(path)
    if os.path.basename(folder) == ".claude" and name in ("settings.json", "settings.local.json"):
        project = os.path.dirname(folder)
        parts = work_parts(project)
        return project == real(ROOT) or len(parts) == 3 and parts[1] == "worktrees"
    logs = fnmatch.fnmatchcase(name, "refusals-*.log") or fnmatch.fnmatchcase(name, "cd-*.json")
    return folder == real(STATE) and logs


def absolute(word, cwd):
    """Return the path that word names for bash in the folder cwd."""
    path = word.value
    if word.bare.startswith("~"):
        path = os.path.expanduser(path)
    return os.path.join(cwd, path)


def writes_file(op, target):
    """Report whether a redirection of this operator and target writes a file,
    and does not copy a descriptor."""
    return op in WRITES and not (op == ">&" and re.fullmatch(r"\d*-?", target.value))


def check_write(word, cwd):
    """Refuse a redirection or tee that writes a protected file."""
    if not word.built and protected(absolute(word, cwd)):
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


def check_file_writer(name, args, cwd):
    """Refuse a cp, mv, ln, install or truncate that writes a protected file:
    its destination, a file that it makes in a destination folder, or a file
    of truncate. A path that a variable builds is not checked. An option that
    no table lists is read both ways (see sweep)."""
    letters, names = FILE_WRITERS[name]
    for _, _, operands, values in option_readings(args, letters, names):
        target = next((w for o, w in values if o == "t" or o.startswith("--") and long_option(o, "target-directory")),
                      None)
        if name == "truncate":
            destinations, sources = operands, []
        elif target:
            destinations, sources = [target], operands
        else:
            destinations, sources = operands[-1:], operands[:-1]
        for word in destinations:
            if word.built:
                continue
            path = absolute(word, cwd)
            folder = target or word.value.endswith("/") or os.path.isdir(path)
            made = [os.path.join(path, os.path.basename(s.value.rstrip("/"))) for s in sources if folder and not s.built]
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
EXPANSION = re.compile(r"\$\{(\w+)\}|\$(\w+)|\$\{[^}]*\}|\$\([^)]*\)|`[^`]*`|\$[@*#?$!-]|[<>]\(.*\)", re.S)
GLOB = re.compile(r"[*?\[]")
QUOTED_GLOB = re.compile(r"\[([*?\[])\]")
MAX_WORDS = 1000


def literal(text):
    """Return the glob pattern that names only text."""
    return GLOB.sub(r"[\g<0>]", text)


def files(pattern):
    """Return the files that the glob pattern names. A pattern with no glob
    character, or only quoted ones, names itself: a look at the folder for each
    word of a long quoted text can take longer than the time limit."""
    if not GLOB.search(QUOTED_GLOB.sub("", pattern)):
        return [QUOTED_GLOB.sub(r"\1", pattern)]
    import glob  # Only a pattern needs it.

    return glob.glob(pattern)


def expanded(text, texts):
    """Return the text of an expansion as written, with the value of each
    variable of KNOWN and of texts, and with UNKNOWN for each other part."""
    if text.endswith('"'):
        text = text.lstrip("$")[1:-1]
    known = {**texts, **{name: os.environ.get(name) or UNKNOWN for name in KNOWN}}
    return EXPANSION.sub(lambda match: known.get(match[1] or match[2], UNKNOWN), text)


def brace_words(chars):
    """Return the words that the braces of chars give. chars holds pairs of a
    character and whether it is unquoted."""
    depth, start, commas = 0, 0, []
    for at, (char, plain) in enumerate(chars):
        if not plain or char not in "{,}":
            continue
        if char == "{":
            if depth == 0:
                start, commas = at, []
            depth += 1
        elif char == "," and depth == 1:
            commas.append(at)
        elif char == "}" and depth > 0:
            depth -= 1
            if depth:
                continue
            if commas:
                ends = [start] + commas + [at]
                middles = [w for a, b in zip(ends, ends[1:]) for w in brace_words(chars[a + 1:b])]
            elif ".." in "".join(c for c, p in chars[start + 1:at] if p):
                middles = [[(UNKNOWN, False)]]
            else:
                continue
            tails = brace_words(chars[at + 1:])
            if len(middles) * len(tails) > MAX_WORDS:
                raise unreadable("its braces give too many words")
            return [chars[:start] + middle + tail for middle in middles for tail in tails]
    return [chars]


def patterns(word):
    """Return the texts that word gives, each as a glob pattern with the
    quoted glob characters in brackets."""
    chars = []
    for text, kind in word.parts:
        if kind == UNKNOWN:
            text = expanded(text, word.texts)
        chars += [(char, kind not in ("\0", UNKNOWN)) for char in text]
    found = []
    for tokens in brace_words(chars):
        text = "".join(char if plain else literal(char) for char, plain in tokens)
        found.append(os.path.expanduser(text) if tokens[:1] == [("~", True)] else text)
    return found


def set_texts(commands, text):
    """Fill the texts of the words of commands: the value of each variable that
    the call sets as name=value to a known text, and names no other time."""
    for word in [w for command in commands for w in command.assigned]:
        name, equals, _ = word.value.partition("=")
        found = patterns(option_word(word, len(name) + 1))
        mentions = re.findall(r"(?<![\w${])%s(?!\w)" % re.escape(name), text)
        if len(mentions) == 1 and len(found) == 1 and not GLOB.search(found[0]):
            word.texts[name] = found[0]


def named_paths(word):
    """Return the patterns of the paths that word can give a program: the whole
    word, and the part after an option letter or after one of = @ < , and :,
    also in a file: address."""
    found = set()
    for text in patterns(word):
        found.add(text)
        if text.startswith("-"):
            found.add(text[2:])
        for match in re.finditer("[=@<,:]", text):
            rest = text[match.end():]
            found.add(re.sub(r"^//[^/]*(?=/)", "", rest) if match[0] == ":" else os.path.expanduser(rest))
    return found - {""}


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


def can_be_secret(path):
    """Report whether the pattern path can name a secret."""
    if UNKNOWN in path:
        path = path.replace(UNKNOWN, "*")
        name = os.path.basename(path)
        return is_environ(path) or name == "environ" or name.startswith(".") and fnmatch.fnmatchcase(LOGIN, name)
    return is_environ(path) or any(is_secret(file) for file in files(path))


def holds_secret(path):
    """Report whether a folder that the pattern path names holds a secret, at
    any depth."""
    if UNKNOWN in path:
        name = os.path.basename(path.rstrip("/."))
        return name.startswith(".") and fnmatch.fnmatchcase(".claude", name) or path.startswith("/proc/")
    configs = [os.path.join(home(), ".claude")] + [os.path.join(START, os.environ.get(v) or "") for v in CONFIGS]
    logins = [real(os.path.join(f, LOGIN)) for f in configs]
    for path in files(path):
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
        args, "efmABCdD", ("regexp", "file", "include", "exclude", "exclude-dir"), {})[0]
    if not has(short, long, "e", "regexp", "file") and "f" not in short:
        other = other[1:]
    files = [w for option, w in values if option == "f" or option.startswith("--") and long_option(option, "file")]
    return files, other, name == "rg" or "R" in short or has(short, long, "r", "recursive", "dereference-recursive")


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


def check_secret_words(words, folders):
    if any(can_be_secret(os.path.join(folder, text)) for word in words for text in named_paths(word) for folder in folders):
        raise secret_refusal()


def check_secret_folders(words, folders):
    """Refuse a read of each file below the folders that words name. No word is
    the folder of the shell."""
    if any(holds_secret(os.path.join(folder, text)) for text in [t for w in words for t in patterns(w)] or ["."]
           for folder in folders):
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


def writes_config(options, name, args, names):
    """Report whether git writes a config or a hook. names holds the variables
    that the call sets."""
    if name == "config":
        return not all(config_reads(short, long, [w.value for w in other])
                       for short, long, other, _ in option_readings(args, "f", CONFIG_VALUES, CONFIG_FLAGS))
    if name == "remote":
        words = [w for w in args if not w.value.startswith("-")]
        return bool(words) and (words[0].built or words[0].value in REMOTE_WRITES)
    return name == "init" and (
        any(long_option(w.value, "template") for w in args)
        or any(w.value == "-c" or w.value.startswith("--config-env") for w in options)
        or any(re.match("GIT_(TEMPLATE_DIR|CONFIG_(COUNT|KEY|VALUE|PARAMETERS))", n) for n in names))


def check_git_config(args, names):
    for options, subcommand, rest in git_parts(args):
        if subcommand and writes_config(options, subcommand.value, rest, names):
            raise Refusal("git-config", "no member changes a git config or a hook: in a worktree they are those of the "
                          "main checkout, and they can run a command as the user. Ask the lead. For a throwaway "
                          "repository, put the git commands in a script file and run it")


# herdr.

HERDR = ("hc", "herdr", "herdr-core", "herdr-app")
SETTERS = ("export", "declare", "typeset", "readonly", "local", "unset")


def changed_names(before, words):
    """Return the names of the variables that a command sets or removes. words
    is the command behind its wrappers, and before holds the words in front of
    it: its assignments, and the words of a wrapper such as env -u."""
    texts = []
    for word in before:
        name, equals, value = word.value.partition("=")
        if equals and long_option(name, "unset"):
            texts.append(value)
        else:
            texts.append(re.sub("^-[^-u]*u", "", word.value))
    if words and name_of(words[0]) in SETTERS:
        texts += [w.value for w in words[1:]]
    return {match.group() for match in map(PARAMETER.match, texts) if match}


def check_hc(words, names):
    """Refuse a change of a variable of herdr, herdr, and a command that
    controls the team."""
    if any(name.startswith("HC_") for name in names):
        raise Refusal("hc", "do not change HC_* variables")
    name = name_of(words[0]) if words else ""
    control = name == "agent-team" and len(words) > 1 and (words[1].built or words[1].value in TEAM_COMMANDS)
    if name in HERDR or control:
        raise Refusal("hc", "no member runs herdr or controls the team. Use SendMessage for another member, and ask "
                      "the lead for the state of the team")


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


def has(short, long, letter, *names):
    """Report whether the options hold the short option letter, or one of the
    long options names."""
    return letter in short or any(long_option(v, *names) for v in long)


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
    return Word(word.value[at:], word.bare[at:], word.built, word.quoted, parts, word.texts)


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
    substitution. A path that a variable builds is not checked."""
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
    if name == "rm":
        short, long, _ = options_of(args, "")
        if "r" in short or has(short, long, "R", "recursive"):
            yield ALWAYS
    elif name in ("chmod", "chown", "chgrp"):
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
    if name == "rm":
        return Refusal("destructive", "do not run a recursive rm. Use `rm -f` on file names, or "
                       "`find '<folder>' -mindepth 1 -depth -delete` on a literal folder")
    return Refusal("destructive", "%s can remove or change many files, so give it only literal absolute paths "
                   "below the project, the work folder or a temporary folder" % name)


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


def check_task_read(command, files, cwd):
    """Refuse a cat, or a sed that only prints, that shows a task file in the
    output of the call. The auto mode of Claude Code can refuse such a read and
    give no reason. A command in a pipe, a substitution or a file is not
    refused: its output does not reach the call."""
    if command.hidden:
        return
    for word in files + [target for op, target in command.redirects if op in ("<", "<>")]:
        path = absolute(word, cwd)
        paths = [path]
        if word.built and re.search(r"[*?\[]", word.value):
            import glob  # Only a glob needs it.

            paths = glob.glob(path)
        if any(task_file(p) for p in paths):
            raise Refusal("task-read", "Read task files with the Read tool, one file per call.")


def check_cat(command, args):
    """Refuse a cat that waits for input. Return its files."""
    _, long, other = options_of(args, "")
    files = [w for w in other if w.value != "-"]
    fed = command.fed or any(op in READS for op, _ in command.redirects)
    if not files and not fed and not {"--help", "--version"} & set(long):
        raise Refusal("no-input", "`cat` with no file waits for input that never comes. Give it a file")
    return files


class Call:
    """One Bash or Monitor call, and what its rules read."""

    def __init__(self, commands, cwd, record):
        self.commands, self.cwd, self.record = commands, cwd, record
        self.top = [c for c in commands if not c.scope]
        self.readings = {id(c): unwrap(c.words) for c in commands}
        self.cd_scopes = [c.scope for c in commands if c.scope and self.cd_words(c)]
        # The place of the first cd of the call that is not in a subshell. A
        # command of a subshell that follows it runs in the folder of the cd.
        self.cd_top = next((i for i, c in enumerate(commands) if not c.scope and self.cd_words(c)), len(commands))
        # The variables that the call sets.
        self.names = set().union(*(changed_names(c.assigned + c.words[:len(c.words) - len(words)], words)
                                   for c in commands for words, _ in self.readings[id(c)]))
        self.xargs = any("xargs" in wrappers for c in commands for _, wrappers in self.readings[id(c)])

    def cd_words(self, command):
        return next((words for words, _ in self.readings[id(command)] if words and words[0].value in CD), None)

    def folders(self, command):
        """Return the patterns of the folders where command can run: the folder of
        the shell, and each one that a cd before it in the same subshell names."""
        found = [literal(self.cwd)]
        for other in self.commands[:self.commands.index(command)]:
            words = self.cd_words(other)
            if words and other.scope and command.scope[:len(other.scope)] == other.scope:
                found += [os.path.join(found[-1], text) for word in words[1:] for text in patterns(word)
                          if not text.startswith("-")]
        return found

    def check(self):
        for command in self.commands:
            if not command.scope and len(self.top) > 1 and self.cd_words(command):
                raise Refusal("cd", "run `cd` as the only command of its call, or run one command in "
                              "another folder with a subshell: `(cd '<folder>' && <command>)`")
            if not command.scope and any(is_environ(os.path.join(self.cwd, text, "environ"))
                                         for word in self.cd_words(command) or [] for text in patterns(word)):
                raise secret_refusal()
            for words, wrappers in self.readings[id(command)]:
                before = command.assigned + command.words[:len(command.words) - len(words)]
                check_hc(words, changed_names(before, words))
                self.program(command, words, wrappers)
            for op, target in command.redirects:
                if writes_file(op, target):
                    check_write(target, self.cwd)
                if op in ("<", "<>"):
                    check_secret_words([target], self.folders(command))

    def program(self, command, words, wrappers, in_find=False):
        """Apply the rules to one program. in_find is true for a program behind
        -exec of find, whose start folders are literal and not broad when the
        program removes files."""
        if not words:
            return
        if words[0].built:
            raise shell_refusal()
        name, args = name_of(words[0]), words[1:]
        check_secret_read(name, args, self.folders(command))
        if name in SHELLS:
            check_shell(args, self.cwd)
        elif name in ("source", "."):
            check_source(args, self.cwd)
        elif name == "eval":
            raise shell_refusal()
        elif name == "git":
            check_git_config(args, self.names)
            self.git(command, args, wrappers or command.assigned or in_find)
        elif name == "find":
            self.find(command, args)
        elif name in ("sed", "gsed"):
            check_sed(args)
            shown = printed_files(args)
            if shown is not None:
                check_task_read(command, shown, self.cwd)
        elif name == "cat" and not in_find:
            check_task_read(command, check_cat(command, args), self.cwd)
        elif name == "tee":
            for word in options_of(args, "")[2]:
                check_write(word, self.cwd)
        elif name in FILE_WRITERS:
            check_file_writer(name, args, self.cwd)
        for paths in destructive_paths(name, args):
            if paths == ALWAYS or "xargs" in wrappers or any(broad(p) for p in paths if not (in_find and p.value == "{}")):
                raise destructive_refusal(name)

    def find(self, command, args):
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
                    check_hc(words, changed_names(rest[at + 1:end - len(words)], words))
                    self.program(command, words, wrappers, in_find=True)
                at = end
            at += 1
        if "-delete" in values and not safe:
            raise destructive_refusal("find")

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
    if subcommand == "branch" and forced_delete(args):
        raise Refusal("git-force", "do not force the delete of a branch. Use `git branch -d`, and ask the user "
                      "when git refuses")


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
    call = Call(parse(command), cwd, record)
    call.check()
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


def main():
    try:
        data = json.load(sys.stdin)
        tool = data["tool_name"]
        tool_input = data.get("tool_input")
    except Exception:
        refuse("", "parse", "parse: the guard cannot read the hook input", "")
        return
    if tool not in SHELL_TOOLS and tool not in FILE_TOOLS and tool not in READ_TOOLS:
        return
    text = ""
    try:
        if not isinstance(tool_input, dict):
            raise unreadable("the call has no input")
        if tool in READ_TOOLS:
            text = tool_input.get(READ_TOOLS[tool], "" if tool == "Grep" else None)
            if not isinstance(text, str):
                raise unreadable("the call has no path")
            path = os.path.join(str(data.get("cwd") or ""), os.path.expanduser(text))
            if is_secret(path) or tool == "Grep" and holds_secret(literal(path)):
                raise secret_refusal()
            return
        if tool in FILE_TOOLS:
            text = tool_input.get(FILE_TOOLS[tool])
            if not isinstance(text, str):
                raise unreadable("the call has no path")
            if protected(os.path.join(str(data.get("cwd") or ""), text)):
                refuse_protected()
            return
        text = tool_input.get("command")
        if text is None and tool == "Monitor" and "ws" in tool_input:
            return
        if not isinstance(text, str):
            raise unreadable("the call has no command")
        check_call(tool, data, text)
    except Refusal as refusal:
        refuse(tool, refusal.rule, "%s: %s" % (refusal.rule, refusal), text if isinstance(text, str) else "")


if __name__ == "__main__":
    main()
