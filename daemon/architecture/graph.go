package architecture

import (
	"fmt"
	"strings"
)

// usesOf is what each folder reaches into, by its path.
func usesOf(folders []Folder) map[string][]string {
	uses := map[string][]string{}
	for _, folder := range folders {
		uses[folder.Path] = folder.Uses
	}
	return uses
}

// layerProblems are the imports that go against the order the project declares: a folder in a layer that reaches into
// one above it. A folder the order does not name is left out, and none is read before the project declares an order.
func layerProblems(facts Facts, choices Choices) []Problem {
	layers := choices.layers()
	level := map[string]int{}
	for index, layer := range layers {
		for _, folder := range layer {
			if _, named := level[folder]; !named {
				level[folder] = index
			}
		}
	}
	found := []Problem{}
	for _, folder := range facts.Folders {
		own, named := level[folder.Path]
		if !named {
			continue
		}
		for _, used := range folder.Uses {
			above, known := level[used]
			if !known || above <= own {
				continue
			}
			found = append(found, problem(LayeringRule, folder.Path+"+"+used,
				fmt.Sprintf("%s is in layer %d and reaches into %s in layer %d, above it: the order the project declares says it should not.", folderLabel(folder.Path), own+1, folderLabel(used), above+1),
				fmt.Sprintf("Move what %s needs from it into a layer below, or let %s reach into it instead.", folderLabel(folder.Path), folderLabel(used))))
		}
	}
	return found
}

// forbiddenProblems are the imports the project forbade: a folder under one side of a rule that reaches into one under
// the other. A rule names a folder or a prefix of one, so a whole area can be forbidden at once.
func forbiddenProblems(facts Facts, choices Choices) []Problem {
	rules := choices.forbidden()
	if len(rules) == 0 {
		return []Problem{}
	}
	found := []Problem{}
	for _, folder := range facts.Folders {
		for _, used := range folder.Uses {
			if !forbiddenEdge(folder.Path, used, rules) {
				continue
			}
			found = append(found, problem(ForbiddenRule, folder.Path+"->"+used,
				fmt.Sprintf("%s reaches into %s, which the project forbids.", folderLabel(folder.Path), folderLabel(used)),
				fmt.Sprintf("Remove the dependency, or move what %s needs from %s into a part both of them may use.", folderLabel(folder.Path), folderLabel(used))))
		}
	}
	return found
}

// forbiddenEdge tells whether one folder reaching into another is forbidden by one of the project's rules.
func forbiddenEdge(from, to string, rules []Forbidden) bool {
	for _, rule := range rules {
		if underFolder(from, rule.From) && underFolder(to, rule.To) {
			return true
		}
	}
	return false
}

// underFolder tells whether a folder is the one a prefix names, or one below it. The root's prefix names every folder.
func underFolder(folder, prefix string) bool {
	prefix = strings.Trim(prefix, "/")
	if prefix == "" || prefix == "." {
		return true
	}
	return folder == prefix || strings.HasPrefix(folder, prefix+"/")
}
