// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package claude_test

import (
	"maps"
	"strings"
)

// stepKind is a kind of argument that a loop of the guard reads: the argument, the text before and behind the
// command, where %c stands for the command, and the text before and behind the loop.
type stepKind struct{ arg, before, behind, start, end string }

// countedKind gives a kind of argument for each count of its parts. TestGuardStepsCountEachLoop has count parts, or
// does not have the kind when count is 0. TestGuardStepsGrowWithWork compares small with large. The work for a step
// grows at most limit times between them, or maxGrowth times when limit is 0.
type countedKind struct {
	count, small, large int
	kind                func(n int) stepKind
	limit               float64
}

// growing returns the kind that kind gives, for the counts small and large.
func growing(small, large int, kind func(n int) stepKind) countedKind {
	return countedKind{small: small, large: large, kind: kind}
}

// counted returns growing with the count of TestGuardStepsCountEachLoop.
func counted(count, small, large int, kind func(n int) stepKind) countedKind {
	return countedKind{count: count, small: small, large: large, kind: kind}
}

// upTo returns kind with its own limit.
func (kind countedKind) upTo(limit float64) countedKind {
	kind.limit = limit
	return kind
}

// inArg returns a kind whose argument is text with the parts in the place of %s. numbered makes them from form.
func inArg(text, form string) func(n int) stepKind {
	return func(n int) stepKind { return stepKind{arg: strings.ReplaceAll(text, "%s", numbered(n, form))} }
}

// around returns a kind with parts in front of the command and behind it. The texts before and behind have them in the
// place of %s.
func around(before, beforeForm, behind, behindForm string) func(n int) stepKind {
	return func(n int) stepKind {
		return stepKind{
			arg:    "x",
			before: strings.ReplaceAll(before, "%s", numbered(n, beforeForm)),
			behind: strings.ReplaceAll(behind, "%s", numbered(n, behindForm)),
		}
	}
}

// before returns around with parts in front of the command only.
func before(text, form string) func(n int) stepKind { return around(text, form, "", "") }

// behind returns around with parts behind the command only.
func behind(form string) func(n int) stepKind { return around("", "", "%s", form) }

// inText returns kind with the command in the quoted text of another program.
func inText(start, end string, kind func(n int) stepKind) func(n int) stepKind {
	return func(n int) stepKind { return stepKind{arg: kind(n).arg, before: start, behind: end} }
}

// setBefore returns the kind that uses the variable p, whose value has the parts of form.
func setBefore(form string) func(n int) stepKind {
	return func(n int) stepKind { return stepKind{arg: "$p", start: "p='" + numbered(n, form) + "'; "} }
}

// withHome returns kind with a HOME that the call sets.
func withHome(kind func(n int) stepKind) func(n int) stepKind {
	return func(n int) stepKind { return stepKind{arg: kind(n).arg, start: "HOME={own}; "} }
}

const (
	stepFiles = "{own}/many/*/*"
	gitText   = "git submodule foreach '"
	stepBrace = "{own}/d/{x,n0,n1,n2,n3,n4,n5,n6}/{x%s}"
	// Behind an open brace, a step is a look at 3000 characters (LOOK). It runs more lines than the other steps do.
	braceGrowth = 5
)

// argumentKinds returns the kinds whose parts are in the argument, by their names.
func argumentKinds() map[string]countedKind {
	return map[string]countedKind{
		"a glob":                   counted(1, 3, 12, inArg("%s", stepFiles+" ")),
		"a glob with the value":    counted(1, 2, 8, inArg("%s", "{own}/many/*/$w* ")),
		"a brace":                  counted(17, 8, 32, inArg(stepBrace, ",m#")),
		"many words":               counted(150, 150, 600, inArg("%s", "x ")),
		"a word with many parts":   counted(200, 200, 800, inArg("%s", ":x")),
		"many new paths":           counted(12, 8, 32, inArg("%s", "{own}/$w/# ")),
		"a long path":              counted(100, 100, 400, inArg("{own}/%sx", "d/../")),
		"unknown options":          counted(6, 25, 100, inArg("%sx", "--u#=x ")),
		"many folder options":      counted(6, 1, 4, inArg("%sx", "-C d ")),
		"a quoted text":            counted(20, 20, 80, inArg("'%s'", "cat a b; tee c; ")),
		"a glob of repositories":   counted(1, 3, 12, inArg("%s", "{own}/many/*/ ")),
		"a glob in a text":         counted(1, 2, 8, inText("flock l -c '", "; ls'", inArg("%s", stepFiles+" "))),
		"a glob in a text of git":  counted(1, 2, 8, inText(gitText, "'", inArg("%s", stepFiles+" "))),
		"a brace in a text":        counted(17, 17, 68, inText("flock l -c '", "; ls'", inArg(stepBrace, ",m#"))),
		"open braces":              growing(50, 200, inArg("$w%s", "{")).upTo(braceGrowth),
		"open braces with a comma": growing(40, 160, inArg("$w%s", "{,")).upTo(braceGrowth),
		"open braces with a dot":   growing(25, 100, inArg("$w%s", "{.a")).upTo(braceGrowth),
		"open braces in words":     growing(25, 100, inArg("%s", "{{{{{{xxxx ")),
		"braces in braces": growing(25, 100, func(n int) stepKind {
			return stepKind{arg: "$w" + strings.Repeat("{a,", n) + "b" + strings.Repeat("}", n)}
		}).upTo(4),
		"open brackets":         growing(200, 1000, inArg("$w%s", "[")),
		"open classes":          growing(100, 400, inArg("$w%s]", "[[:a")),
		"brackets":              growing(100, 400, inArg("$w%s", "[a]")),
		"folders of a glob":     growing(25, 100, inArg("$w%s", "/x*")),
		"a glob in a brace":     growing(25, 100, inArg("{own}/many/{%sx}/*", "#,")),
		"words git":             growing(30, 120, inArg("%s", "git log ")),
		"words git init":        growing(12, 48, inArg("%s", "git init {tmp}/n# ")),
		"words cp":              growing(25, 100, inArg("%s", "cp a b# ")),
		"many paths":            growing(15, 60, inArg("%s", "{tmp}/d/x# ")),
		"many scripts":          growing(20, 80, inArg("%s", "-e 's/a/b/' ")),
		"a long script":         growing(40, 160, inArg("-n '%s'", "/a#/,/b/{s/x/y/;p};")),
		"an expression of find": growing(40, 160, inArg("%s", "-name a# -o ")),
		"many -exec rm":         growing(20, 80, inArg("%s", "-exec rm -f {} + ")),
		"short options":         growing(25, 100, inArg("-%s", "r")),
		"options with a value":  growing(25, 100, inArg("%s", "-e x# ")),
		"the value many times":  growing(100, 400, inArg("%s", "$w ")),
		"the value in a word":   growing(100, 400, inArg("x%s", "$w")),
		"the value in a text":   growing(20, 80, inArg("'%s'", "ls $w; ")),
		"the value in quotes":   growing(100, 400, inArg(`"%s"`, "$w ")),
		"defaults":              growing(15, 60, inArg("%s", "${x:-a b} ")),
		"defaults in defaults": growing(25, 100, func(n int) stepKind {
			return stepKind{arg: "$w" + strings.Repeat("${x:-", n) + "a" + strings.Repeat("}", n)}
		}),
		"blanks in a value":  growing(50, 200, setBefore("f# ")),
		"a long value":       growing(100, 400, setBefore("a/:=")),
		"a word with equals": growing(100, 400, inArg("%s", "a=")),
		"a word with commas": growing(100, 400, inArg("%s", "a,")),
		"a word with ..":     growing(100, 400, inArg("%s", "../")),
		"words with a ~":     growing(4, 16, withHome(inArg("%s", "~/x# "))),
		"a text with a ~":    growing(5, 20, withHome(inArg("'%s'", "tee ~/x#; "))),
		"a text with cd":     growing(10, 40, inArg("'%s'", "cd d#; cp a b; ")),
		"many quoted texts":  growing(20, 80, inArg("%s", "'ls a; ls b' ")),
		"substitutions":      growing(10, 40, inArg("%s", "$(ls #) ")),
	}
}

// aroundKinds returns the kinds whose parts are before or behind the command or the loop, by their names.
func aroundKinds() map[string]countedKind {
	folders := func(n, parts int) string {
		return "(" + numbered(n, "cd {own}/"+strings.Repeat("d/../", parts)+"many/#; ")
	}
	return map[string]countedKind{
		"many cd and a folder": counted(10, 5, 20, func(n int) stepKind {
			arg := "-C {own}/" + strings.Repeat("d/../", 100) + "x" + strings.Repeat(" x", 4*n)
			return stepKind{arg: arg, start: folders(n, 10), end: ")"}
		}),
		"many cd of a glob": counted(10, 5, 20, func(n int) stepKind {
			return stepKind{arg: "x", start: "(" + strings.Repeat("cd {own}/many/*; ", n), end: ")"}
		}),
		"many cd and redirects": counted(10, 5, 20, func(n int) stepKind {
			return stepKind{arg: "x", behind: numbered(n*4/5, " >x#"), start: folders(n, 10), end: ")"}
		}),
		"many cd and commands": counted(20, 4, 16, func(n int) stepKind {
			return stepKind{arg: "x", behind: strings.Repeat("; %c", n*3/4), start: folders(n, 30), end: ")"}
		}),
		"many redirects":       counted(30, 30, 120, behind(" >x#")),
		"a redirect of a glob": counted(1, 4, 16, behind(" <"+stepFiles)),
		"many assignments":     counted(30, 30, 120, before("%s", "A#=x ")),
		// Each reading of the options of sudo looks at each wrapper. The guard reads fewer than 12 of them.
		"many wrappers":          counted(4, 1, 6, before("%s", "sudo -A ")).upTo(4),
		"many -exec":             counted(20, 10, 100, around("find d%s -exec ", " -exec cat {} +", " {} +", "")),
		"many commands":          growing(15, 60, before("%s", "ls; ")),
		"a pipe":                 growing(15, 60, before("%s", "ls | ")),
		"a dump in a pipe":       growing(5, 20, before("%s", "env | sort; ")),
		"many functions":         growing(15, 60, before("%s", "f#() { ls; }; ")),
		"many subshells":         growing(12, 48, before("%s", "(exec >f#; ls); ")),
		"assignments":            growing(15, 60, before("%s", "A#=x; ")),
		"a loop with many words": growing(100, 400, before("for x in%s; do ls; done; ", " a#")),
		"a case":                 growing(20, 80, before("case x in %s esac; ", "a#) ls;;")),
		"subshells in subshells": growing(15, 60, around("%s", "( ", "%s", " )")),
		"cd in the loop":         growing(5, 20, around("(%s", "cd d#; ", ")", "")),
		"cd and a command":       growing(5, 20, around("(%s", "cd d#; ls; ", ")", "")),
		"redirects from files":   growing(30, 120, behind(" <x#")),
		"protected redirects":    growing(30, 120, behind(" >.claude/x#")),
		"a here string":          growing(200, 800, around("", "", " <<<%s", "x")),
		"wrappers with a value":  growing(15, 60, before("%s", "nice -n 5 ")),
		"timeouts":               growing(15, 60, before("%s", "timeout 5 ")),
		"env with values":        growing(25, 100, before("env %s", "A#=x ")),
		"env with names":         growing(25, 100, before("env %s", "-u A# ")),
		"assignments in a text of git": growing(5, 20,
			before(gitText+"%s'; ", `p#=x; ls "$p#"; `)),
		"a text of git with more syntax": growing(1, 4, before(gitText+"%s'; ",
			`case a in b#) ls >f;; esac; p#=x; a=("x$p#" y); [[ a == b ]]; `+
				`echo $((1+2)) "${b:-{c,d}}" "$p#" | sort - <<<x; `)),
	}
}

// countedKinds returns the kinds of argument by their names.
func countedKinds() map[string]countedKind {
	kinds := argumentKinds()
	maps.Copy(kinds, aroundKinds())
	return kinds
}

// stepKinds returns the kinds of TestGuardStepsCountEachLoop with their count.
func stepKinds() map[string]stepKind {
	kinds := map[string]stepKind{}
	for name, kind := range countedKinds() {
		if kind.count > 0 {
			kinds[name] = kind.kind(kind.count)
		}
	}
	return kinds
}
