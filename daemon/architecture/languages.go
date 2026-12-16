package architecture

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/odvcencio/gotreesitter"
	clang "github.com/odvcencio/gotreesitter/grammars/c"
	"github.com/odvcencio/gotreesitter/grammars/c_sharp"
	cpplang "github.com/odvcencio/gotreesitter/grammars/cpp"
	golang "github.com/odvcencio/gotreesitter/grammars/go"
	"github.com/odvcencio/gotreesitter/grammars/java"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
	"github.com/odvcencio/gotreesitter/grammars/php"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/ruby"
	"github.com/odvcencio/gotreesitter/grammars/rust"
	"github.com/odvcencio/gotreesitter/grammars/tsx"
	"github.com/odvcencio/gotreesitter/grammars/typescript"
)

// grammar is one of the languages the scan reads, and the grammar that reads it.
type grammar struct {
	name     string
	language func() *gotreesitter.Language
}

// grammarsByExtension are the languages the scan reads, by the extensions their files have. Each grammar is its own
// package, so a binary links these twelve and not the catalogue's two hundred.
var grammarsByExtension = map[string]grammar{
	".go": {"go", golang.Language},
	".js": {"javascript", javascript.Language}, ".jsx": {"javascript", javascript.Language},
	".mjs": {"javascript", javascript.Language}, ".cjs": {"javascript", javascript.Language},
	".ts": {"typescript", typescript.Language}, ".tsx": {"tsx", tsx.Language},
	".py": {"python", python.Language}, ".rs": {"rust", rust.Language}, ".java": {"java", java.Language},
	".c": {"c", clang.Language}, ".h": {"c", clang.Language},
	".cc": {"cpp", cpplang.Language}, ".cpp": {"cpp", cpplang.Language}, ".cxx": {"cpp", cpplang.Language},
	".hpp": {"cpp", cpplang.Language}, ".hh": {"cpp", cpplang.Language}, ".hxx": {"cpp", cpplang.Language},
	".cs": {"c_sharp", c_sharp.Language}, ".rb": {"ruby", ruby.Language}, ".php": {"php", php.Language},
}

// languageLabels are the names the report gives the grammars a project is likely written in; any other is reported
// by the grammar's own name.
var languageLabels = map[string]string{
	"c": "C", "c_sharp": "C#", "cpp": "C++", "go": "Go", "java": "Java", "javascript": "JavaScript", "php": "PHP",
	"python": "Python", "ruby": "Ruby", "rust": "Rust", "tsx": "TypeScript", "typescript": "TypeScript",
}

// grammarOf is the grammar a file is read by, or false when the scan has none for it.
func grammarOf(name string) (grammar, bool) {
	entry, known := grammarsByExtension[strings.ToLower(path.Ext(name))]
	return entry, known
}

// sourceLanguage tells whether a file is one the scan reads as the project's own code.
func sourceLanguage(name string) bool {
	_, known := grammarOf(name)
	return known
}

// readLanguage is the grammar name a file is counted under, empty when the scan has none for it.
func readLanguage(name string) string {
	entry, _ := grammarOf(name)
	return entry.name
}

// languageLabel is what the report calls a grammar.
func languageLabel(name string) string {
	if label, known := languageLabels[name]; known {
		return label
	}
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// parseSource reads a file with its grammar: the tree, the language to read it by, and whether the catalogue could
// parse it at all. A file with a syntax error still gives a tree, which is what a scan of a project under work needs.
func parseSource(name, text string) (*gotreesitter.Tree, *gotreesitter.Language, bool) {
	entry, known := grammarOf(name)
	if !known {
		return nil, nil, false
	}
	lang := entry.language()
	if lang == nil {
		return nil, nil, false
	}
	tree, err := gotreesitter.NewParser(lang).Parse([]byte(text))
	if err != nil || tree == nil || tree.RootNode() == nil {
		if tree != nil {
			tree.Release()
		}
		return nil, nil, false
	}
	return tree, lang, true
}

// fileRead is what a grammar read of one file: what it imports, which of those it loads as it loads (a file graph's
// circle runs through those only), whether it is a way into the project, and what each of its functions is.
type fileRead struct {
	imports   []string
	loaded    map[string]bool
	entry     bool
	functions []functionRead
	// ok tells whether a grammar read the file at all.
	ok bool
}

// treeSource is one file as its grammar read it: the tree, its grammar and text, and the language's name.
type treeSource struct {
	root     *gotreesitter.Node
	lang     *gotreesitter.Language
	source   []byte
	language string
}

// readTree is what a file holds, read by the grammar of its language.
func readTree(name, text string, choices Choices) fileRead {
	tree, lang, ok := parseSource(name, text)
	if !ok {
		return fileRead{}
	}
	defer tree.Release()
	file := treeSource{root: tree.RootNode(), lang: lang, source: []byte(text), language: lang.Name}
	imports := treeImports(file.root, file.lang, file.source, file.language)
	functions := functionsIn(file.root, file.lang, file.source, choices)
	return fileRead{
		imports: imports, loaded: loadedImports(file, imports),
		entry: treeEntry(file, functions), functions: functions, ok: true,
	}
}

// loadedImports are the imports a file runs as it loads. A script's import of types only, and its dynamic `import()`
// or `import.meta.glob`, load nothing then: a circle through them is no circle at load. Every other language loads
// what it imports.
func loadedImports(file treeSource, imports []string) map[string]bool {
	root, lang, source, language := file.root, file.lang, file.source, file.language
	loaded := map[string]bool{}
	if !scriptLanguages[language] {
		for _, spec := range imports {
			loaded[spec] = true
		}
		return loaded
	}
	walkNodes(root, func(node *gotreesitter.Node) {
		if node.Type(lang) == "call_expression" && lazyLoaders[nodeText(node.ChildByFieldName("function", lang), source)] {
			return
		}
		if typesOnly(node, lang, source) {
			return
		}
		for _, spec := range scriptTreeImports(node, lang, source) {
			loaded[spec] = true
		}
	})
	return loaded
}

// scriptLanguages are the grammars whose imports may load nothing: types only, or a module loaded later.
var scriptLanguages = map[string]bool{"typescript": true, "tsx": true, "javascript": true}

// lazyLoaders load a module when they are called, not when the file loads.
var lazyLoaders = map[string]bool{"import": true, "import.meta.glob": true}

// typesOnly tells whether an import or re-export statement brings types alone: `import type …`, `export type … from`,
// or braces whose every name is marked `type`.
func typesOnly(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) bool {
	kind := node.Type(lang)
	if kind != "import_statement" && kind != "export_statement" {
		return false
	}
	text := strings.Join(strings.Fields(node.Text(source)), " ")
	if strings.HasPrefix(text, "import type ") || strings.HasPrefix(text, "export type ") {
		return true
	}
	clause, _, found := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(text, "import "), "export "), " from ")
	if !found || !strings.HasPrefix(clause, "{") || !strings.HasSuffix(clause, "}") {
		return false
	}
	names := strings.Split(strings.Trim(clause, "{} "), ",")
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" && !strings.HasPrefix(name, "type ") {
			return false
		}
	}
	return true
}

func nodeText(node *gotreesitter.Node, source []byte) string {
	if node == nil {
		return ""
	}
	return node.Text(source)
}

// treeEntry tells whether a file is a way into the project: Go's main package, a Python script that runs itself, or
// a file that declares a function main.
func treeEntry(file treeSource, functions []functionRead) bool {
	if file.language == "go" && hasMainPackage(file.root, file.lang, file.source) {
		return true
	}
	if file.language == "python" && runsItself(file.root, file.lang, file.source) {
		return true
	}
	for _, function := range functions {
		if function.Name == "main" && mainFunctionLanguages[file.language] {
			return true
		}
	}
	return false
}

// runsItself tells whether a Python file has the guard that runs it as a script.
func runsItself(root *gotreesitter.Node, lang *gotreesitter.Language, source []byte) bool {
	found := false
	walkNodes(root, func(node *gotreesitter.Node) {
		if node.Type(lang) == "if_statement" && strings.Contains(node.Text(source), "__main__") {
			found = true
		}
	})
	return found
}

// mainFunctionLanguages are the languages where a function named main is a way into the project.
var mainFunctionLanguages = map[string]bool{
	"c": true, "cpp": true, "c_sharp": true, "d": true, "java": true, "kotlin": true, "rust": true, "swift": true,
	"zig": true,
}

// hasMainPackage tells whether a Go file declares package main.
func hasMainPackage(root *gotreesitter.Node, lang *gotreesitter.Language, source []byte) bool {
	main := false
	walkNodes(root, func(node *gotreesitter.Node) {
		if node.Type(lang) == "package_clause" && strings.TrimSpace(node.Text(source)) == "package main" {
			main = true
		}
	})
	return main
}

// functionsIn are the functions a file declares, with what each is worth reading by: how many decisions it makes,
// how many parameters it takes, how many lines it holds and how deep it nests.
func functionsIn(root *gotreesitter.Node, lang *gotreesitter.Language, source []byte, choices Choices) []functionRead {
	language := lang.Name
	cloneLines := choices.limitCount(cloneLinesLimit)
	functions := []functionRead{}
	walkNodes(root, func(node *gotreesitter.Node) {
		if !functionNodeType(node.Type(lang), language) {
			return
		}
		name, named := functionName(node, lang, source)
		if !named {
			return
		}
		body := node.ChildByFieldName("body", lang)
		function := functionRead{
			Name:   name,
			Owner:  functionOwner(node, lang, source),
			Line:   int(node.StartPoint().Row) + 1,
			Points: decisionPoints(node, lang, source),
			Params: parameterCount(node, lang, source),
			Lines:  logicLines(node, lang),
			Nested: insideFunction(node, lang, language),
		}
		if body != nil {
			function.Depth = nestingDepth(node, lang)
			if function.Lines >= cloneLines {
				function.Tokens = bodyTokens(body, lang, source)
			}
		}
		functions = append(functions, function)
	})
	return functions
}

// insideFunction tells whether a node sits inside a function of the file: a callback or a nested function is part of
// the function that holds it, so it is no copy of a function of its own.
func insideFunction(node *gotreesitter.Node, lang *gotreesitter.Language, language string) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if functionNodeType(parent.Type(lang), language) {
			return true
		}
	}
	return false
}

// bodyTokens is a function body as the tokens it holds, comments and formatting left out: two functions that hold the
// same code hold the same tokens, however they are written.
func bodyTokens(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) string {
	tokens := []string{}
	walkNodes(node, func(node *gotreesitter.Node) {
		if node.ChildCount() > 0 || commentNodeType(node.Type(lang)) {
			return
		}
		if text := node.Text(source); text != "" {
			tokens = append(tokens, text)
		}
	})
	return strings.Join(tokens, "\x00")
}

// commentNodeType tells whether a grammar names a comment by one of these types.
func commentNodeType(name string) bool {
	return name == "comment" || name == "line_comment" || name == "block_comment" || name == "documentation_comment"
}

// functionName is the name a function is declared or assigned by; a callback nobody names is no function of the
// project's own.
func functionName(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) (string, bool) {
	if name := node.ChildByFieldName("name", lang); name != nil {
		return name.Text(source), true
	}
	if declarator := node.ChildByFieldName("declarator", lang); declarator != nil {
		if name := declaratorName(declarator, lang, source); name != "" {
			return name, true
		}
	}
	// An arrow or lambda function takes the name it is assigned to, up to three parents above it.
	parent := node.Parent()
	for steps := 0; parent != nil && steps < 3; steps, parent = steps+1, parent.Parent() {
		if !assignmentNodeType(parent.Type(lang)) {
			continue
		}
		for _, field := range []string{"name", "left", "key", "declarator"} {
			if name := parent.ChildByFieldName(field, lang); name != nil {
				return name.Text(source), true
			}
		}
	}
	return "", false
}

// ownerNodeTypes are the declarations a method belongs to, with the field each names its type in.
var ownerNodeTypes = map[string]string{
	"class_declaration":     "name",
	"class_definition":      "name",
	"class_specifier":       "name",
	"class":                 "name",
	"interface_declaration": "name",
	"enum_declaration":      "name",
	"record_declaration":    "name",
	"struct_declaration":    "name",
	"impl_item":             "type",
	"trait_item":            "name",
	"module":                "name",
}

// functionOwner is the type a method belongs to: a Go method's receiver, or the class, impl or module that declares
// it. Empty for a plain function, and for one declared inside another function, which belongs to that function.
func functionOwner(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) string {
	if receiver := node.ChildByFieldName("receiver", lang); receiver != nil && receiver.NamedChildCount() > 0 {
		// The receiver's name comes first (`s *Service`): its type is what the method belongs to.
		if typed := receiver.NamedChild(0).ChildByFieldName("type", lang); typed != nil {
			return firstTypeName(typed, lang, source)
		}
		return ""
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		kind := parent.Type(lang)
		if field, owns := ownerNodeTypes[kind]; owns {
			if name := parent.ChildByFieldName(field, lang); name != nil {
				return firstTypeName(name, lang, source)
			}
			return ""
		}
		if functionNodeType(kind, lang.Name) {
			return ""
		}
	}
	return ""
}

// firstTypeName is the first name a type holds: `Service` of `*Service`, `List` of `List[T]`.
func firstTypeName(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) string {
	found := ""
	walkNodes(node, func(child *gotreesitter.Node) {
		if found != "" {
			return
		}
		switch child.Type(lang) {
		case "type_identifier", "identifier", "constant", "name":
			found = child.Text(source)
		}
	})
	return found
}

// logicLines is how many lines a function holds beside its markup: a page that writes a template is long on the page,
// not in what it decides, and the project's rules count no template line against it.
func logicLines(node *gotreesitter.Node, lang *gotreesitter.Language) int {
	total := int(node.EndPoint().Row-node.StartPoint().Row) + 1
	spans := [][2]int{}
	walkNodes(node, func(child *gotreesitter.Node) {
		if markupNodeTypes[child.Type(lang)] {
			spans = append(spans, [2]int{int(child.StartPoint().Row), int(child.EndPoint().Row)})
		}
	})
	if len(spans) == 0 {
		return total
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return a[0] - b[0] })
	covered, start, end := 0, spans[0][0], spans[0][1]
	for _, span := range spans[1:] {
		if span[0] <= end+1 {
			end = max(end, span[1])
			continue
		}
		covered += end - start + 1
		start, end = span[0], span[1]
	}
	covered += end - start + 1
	return max(0, total-covered)
}

// declaratorName is the name inside a declarator, which is where a C-like grammar puts it: a pointer and a function
// declarator hold it, each behind the one above it.
func declaratorName(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) string {
	for steps := 0; node != nil && steps < 4; steps++ {
		switch node.Type(lang) {
		case "identifier", "field_identifier":
			return node.Text(source)
		}
		next := node.ChildByFieldName("declarator", lang)
		if next == nil {
			next = node.ChildByFieldName("name", lang)
		}
		if next == nil {
			for index := 0; index < node.NamedChildCount(); index++ {
				if child := node.NamedChild(index); child.Type(lang) == "identifier" {
					return child.Text(source)
				}
			}
			return ""
		}
		node = next
	}
	return ""
}

// parameterCount is how many parameters a function names: each child of its parameter list, and every name a single
// declaration of a Go-like grammar holds (as in `a, b int`).
func parameterCount(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) int {
	params := parameterNode(node, lang)
	if params == nil {
		return 0
	}
	count := 0
	for index := 0; index < params.NamedChildCount(); index++ {
		count += parameterNames(params.NamedChild(index), lang)
	}
	// An arrow function may write its one parameter without a list around it.
	if count == 0 && !parameterListNodeType(params.Type(lang)) {
		count = 1
	}
	return count - implicitParameter(params, lang, source)
}

// parameterNode is the node that holds a function's parameters: its list, or the one parameter an arrow function
// writes without a list around it.
func parameterNode(node *gotreesitter.Node, lang *gotreesitter.Language) *gotreesitter.Node {
	if params := node.ChildByFieldName("parameters", lang); params != nil {
		return params
	}
	if params := node.ChildByFieldName("parameter", lang); params != nil {
		return params
	}
	return parameterList(node, lang)
}

// parameterNames are how many parameters one declaration holds: its names, or the one it declares.
func parameterNames(declaration *gotreesitter.Node, lang *gotreesitter.Language) int {
	names := 0
	for child := 0; child < declaration.ChildCount(); child++ {
		if declaration.FieldNameForChild(child, lang) == "name" {
			names++
		}
	}
	if names > 1 {
		return names
	}
	return 1
}

// implicitParameter is the parameter a method of Python takes without its caller passing it.
func implicitParameter(params *gotreesitter.Node, lang *gotreesitter.Language, source []byte) int {
	if lang.Name != "python" || params.NamedChildCount() == 0 {
		return 0
	}
	first := params.NamedChild(0)
	if first == nil {
		return 0
	}
	name := first.Text(source)
	if name == "self" || name == "cls" {
		return 1
	}
	return 0
}

// parameterList is the child of a function that holds its parameters, for a grammar that gives the field no name.
func parameterList(node *gotreesitter.Node, lang *gotreesitter.Language) *gotreesitter.Node {
	for index := 0; index < node.NamedChildCount(); index++ {
		child := node.NamedChild(index)
		if parameterListNodeType(child.Type(lang)) {
			return child
		}
	}
	return nil
}

// decisionPoints is how many decisions a function makes: its branches, its loops, its cases and its boolean
// operators, in whatever grammar read it.
func decisionPoints(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) int {
	points := 0
	walkNodes(node, func(child *gotreesitter.Node) {
		if decisionNodeType(child.Type(lang), lang.Name) {
			points++
			return
		}
		if operatorNodeType(child.Type(lang)) && booleanOperator(child, lang, source) {
			points++
		}
	})
	return points
}

// booleanOperator tells whether a binary node joins its sides with and, or, or their written forms.
func booleanOperator(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) bool {
	operator := node.ChildByFieldName("operator", lang)
	if operator == nil {
		for index := 0; index < node.ChildCount(); index++ {
			if child := node.Child(index); !child.IsNamed() {
				operator = child
				break
			}
		}
	}
	if operator == nil {
		return false
	}
	return booleanOperators[strings.TrimSpace(operator.Text(source))]
}

// nestingDepth is how many blocks of control flow a function holds another one in: its branches inside its loops,
// and what those hold in their turn. It reads the tree, not how the code is laid out, so a wrapped call is no nest.
func nestingDepth(node *gotreesitter.Node, lang *gotreesitter.Language) int {
	deepest := 0
	walkNodes(node, func(child *gotreesitter.Node) {
		if !decisionNodeType(child.Type(lang), lang.Name) {
			return
		}
		depth := 0
		for parent := child.Parent(); parent != nil && parent != node; parent = parent.Parent() {
			if blockNodeType(parent.Type(lang)) {
				depth++
			}
		}
		deepest = max(deepest, max(0, depth-1))
	})
	return deepest
}

// importReaders are the grammars the scan reads imports of, each read from the node that carries them. A grammar
// without a reader still gives its functions and shape, but no edge of the folders: a module path means what its
// language says it means, and guessing one would be worse than leaving it out.
var importReaders = map[string]func(*gotreesitter.Node, *gotreesitter.Language, []byte) []string{
	"go": goTreeImport, "typescript": scriptTreeImports, "tsx": scriptTreeImports, "javascript": scriptTreeImports,
	"python": pythonTreeImports, "rust": rustTreeImport, "java": javaTreeImport, "c": includeTreeImport,
	"cpp": includeTreeImport, "c_sharp": usingTreeImport, "ruby": rubyRequire, "php": phpImports,
}

// treeImports are the paths a file reaches into, read by the grammar: a relative path stays as the file writes it,
// and a language's own module path is turned into the slashes the scan resolves folders by.
func treeImports(root *gotreesitter.Node, lang *gotreesitter.Language, source []byte, language string) []string {
	read, known := importReaders[language]
	if !known {
		return nil
	}
	imports := []string{}
	walkNodes(root, func(node *gotreesitter.Node) {
		imports = append(imports, read(node, lang, source)...)
	})
	return imports
}

// goTreeImport is the path of a Go import spec.
func goTreeImport(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	if node.Type(lang) != "import_spec" {
		return nil
	}
	pathNode := node.ChildByFieldName("path", lang)
	if pathNode == nil {
		return nil
	}
	return []string{unquoteImport(pathNode.Text(source))}
}

// rustTreeImport is the path of a Rust use declaration, and the file a mod declaration names.
func rustTreeImport(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	switch node.Type(lang) {
	case "use_declaration":
		return rustUsePath(node.Text(source))
	case "mod_item":
		if name := node.ChildByFieldName("name", lang); name != nil {
			return []string{"./" + name.Text(source)}
		}
	}
	return nil
}

// javaTreeImport is the class path of a Java import.
func javaTreeImport(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	if node.Type(lang) != "import_declaration" {
		return nil
	}
	return []string{dottedSpec(node.Text(source), "import ")}
}

// usingTreeImport is the namespace of a C# using directive.
func usingTreeImport(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	if node.Type(lang) != "using_directive" {
		return nil
	}
	return []string{dottedSpec(node.Text(source), "using ")}
}

// includeTreeImport is the header a C or C++ include names.
func includeTreeImport(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	if node.Type(lang) != "preproc_include" {
		return nil
	}
	return includeSpec(node.Text(source))
}

// scriptLoaders are the calls that load a module by path: `require`, a dynamic `import`, and Vite's
// `import.meta.glob`, whose pattern names the folder it loads from (`./pages/*.ts` reaches `pages`).
var scriptLoaders = map[string]bool{"require": true, "import": true, "import.meta.glob": true}

// scriptTreeImports are what a JavaScript or TypeScript file imports: an import or re-export, and a require or
// dynamic import of a relative path. A package by name is no part of the project.
func scriptTreeImports(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	switch node.Type(lang) {
	case "import_statement", "export_statement":
		// Only the module it names: an exported declaration holds strings of its own (`split('.')`), none an import.
		from := node.ChildByFieldName("source", lang)
		if from == nil {
			return nil
		}
		return relativeSpecs(stringSpecs(from, lang, source))
	case "call_expression":
		called := node.ChildByFieldName("function", lang)
		if called == nil || !scriptLoaders[called.Text(source)] {
			return nil
		}
		return relativeSpecs(stringSpecs(node.ChildByFieldName("arguments", lang), lang, source))
	}
	return nil
}

// pythonTreeImports are the modules a Python file imports: a module path is turned into slashes, and a relative
// import keeps the dots the folder it sits in needs.
func pythonTreeImports(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	switch node.Type(lang) {
	case "import_statement":
		return dottedSpecs(node, lang, source)
	case "import_from_statement":
		return pythonFromImport(node, lang, source)
	}
	return nil
}

// pythonFromImport is the module and the dots of a `from … import …` statement.
func pythonFromImport(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	text := strings.TrimSpace(node.Text(source))
	text = strings.TrimPrefix(text, "from ")
	module, _, found := strings.Cut(text, " import")
	if !found {
		return nil
	}
	module = strings.TrimSpace(module)
	if relative := strings.HasPrefix(module, "."); relative {
		dots := module[:len(module)-len(strings.TrimLeft(module, "."))]
		rest := strings.Trim(module[len(dots):], " ")
		level := strings.Repeat("../", len(dots)-1)
		if rest == "" {
			return []string{level + "."}
		}
		return []string{level + "./" + strings.ReplaceAll(rest, ".", "/")}
	}
	return []string{strings.ReplaceAll(module, ".", "/")}
}

// rustUsePath is the path of a Rust use declaration, from the crate root, this module, or the one above it.
func rustUsePath(text string) []string {
	spec := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "use "), ";"))
	spec = strings.TrimSpace(spec)
	switch {
	case spec == "":
		return nil
	case strings.HasPrefix(spec, "std::"), strings.HasPrefix(spec, "core::"), strings.HasPrefix(spec, "alloc::"):
		return nil
	case strings.HasPrefix(spec, "crate::"):
		return []string{"src/" + strings.ReplaceAll(strings.TrimPrefix(spec, "crate::"), "::", "/")}
	case strings.HasPrefix(spec, "self::"):
		return []string{"./" + strings.ReplaceAll(strings.TrimPrefix(spec, "self::"), "::", "/")}
	case strings.HasPrefix(spec, "super::"):
		return []string{"../" + strings.ReplaceAll(strings.TrimPrefix(spec, "super::"), "::", "/")}
	case strings.HasPrefix(spec, "::"):
		return nil
	}
	return nil
}

// rubyRequire is the file a Ruby require_relative names; require itself reaches a gem, no part of the project.
func rubyRequire(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	for index := 0; index < node.NamedChildCount(); index++ {
		child := node.NamedChild(index)
		if child.Type(lang) != "identifier" || child.Text(source) != "require_relative" {
			continue
		}
		return relativeSpecs(stringSpecs(node, lang, source))
	}
	return nil
}

// phpImports are the namespace and the files a PHP file uses.
func phpImports(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	kind := node.Type(lang)
	if kind == "namespace_use_clause" {
		return []string{dottedSpec(node.Text(source), "")}
	}
	if !strings.Contains(kind, "include") && !strings.Contains(kind, "require") {
		return nil
	}
	return relativeSpecs(stringSpecs(node, lang, source))
}

// dottedSpec is a module path written with dots, written as the folders it names; a prefix such as `import ` is
// cut from it first.
func dottedSpec(text, prefix string) string {
	spec := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), prefix), ";"))
	spec = strings.TrimPrefix(spec, "static ")
	spec = strings.Trim(spec, `"'\`)
	spec = strings.ReplaceAll(spec, `\`, "/")
	return strings.ReplaceAll(spec, ".", "/")
}

// dottedSpecs are the module names a Python import statement names.
func dottedSpecs(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	found := []string{}
	for index := 0; index < node.NamedChildCount(); index++ {
		child := node.NamedChild(index)
		if child.Type(lang) != "dotted_name" && child.Type(lang) != "identifier" {
			continue
		}
		found = append(found, strings.ReplaceAll(child.Text(source), ".", "/"))
	}
	return found
}

// includeSpec is the path a C or C++ include names; a header an angle bracket points at is a system's.
func includeSpec(text string) []string {
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "#include "))
	if strings.HasPrefix(trimmed, `<`) {
		return nil
	}
	return []string{strings.Trim(trimmed, `"`)}
}

// stringSpecs are the strings a node holds, quoted text unquoted; a language's import statement puts its path in one.
func stringSpecs(node *gotreesitter.Node, lang *gotreesitter.Language, source []byte) []string {
	found := []string{}
	walkNodes(node, func(child *gotreesitter.Node) {
		if strings.HasSuffix(child.Type(lang), "string") || strings.HasSuffix(child.Type(lang), "string_literal") {
			found = append(found, unquoteImport(child.Text(source)))
		}
	})
	return found
}

// relativeSpecs are the specs that start in the file's own folder, which are the only ones a file graph may follow.
func relativeSpecs(specs []string) []string {
	found := []string{}
	for _, spec := range specs {
		if strings.HasPrefix(spec, ".") {
			found = append(found, spec)
		}
	}
	return found
}

// unquoteImport is a path with the quotes its language writes around it cut away.
func unquoteImport(text string) string {
	if unquoted, err := strconv.Unquote(text); err == nil {
		return unquoted
	}
	return strings.Trim(text, "\"'`")
}

// functionNodeType tells whether a node declares or assigns a function. A grammar the table does not name is read
// by the names its node kinds share.
func functionNodeType(name, language string) bool {
	if known, found := functionNodeTypes[language]; found {
		for _, each := range known {
			if name == each {
				return true
			}
		}
		return false
	}
	return genericFunctionTypes[name]
}

// assignmentNodeType tells whether a node gives the function below it a name.
func assignmentNodeType(name string) bool {
	return assignmentNodeTypes[name]
}

// decisionNodeType tells whether a node is a branch, a loop, a case or a handler. A grammar that names one by a
// keyword alone, as Ruby does, is read by its own set: the same word is only a token in most others.
func decisionNodeType(name, language string) bool {
	if decisionNodeTypes[name] {
		return true
	}
	return languageDecisionNodes[language][name]
}

// languageDecisionNodes are the decision kinds a grammar names by a keyword alone, which the generic set cannot hold
// without counting the keyword in every other grammar too.
var languageDecisionNodes = map[string]map[string]bool{
	"ruby": {"if": true, "unless": true, "elsif": true, "while": true, "until": true, "case": true, "when": true, "rescue": true},
}

// blockNodeType tells whether a node is a block of statements, which is what a function nests through.
func blockNodeType(name string) bool { return blockNodeTypes[name] }

// operatorNodeType tells whether a node is a binary expression whose operator may join two conditions.
func operatorNodeType(name string) bool { return operatorNodeTypes[name] }

// parameterListNodeType tells whether a node holds a function's parameters.
func parameterListNodeType(name string) bool { return parameterListNodeTypes[name] }

// walkNodes is every node below root, root included.
func walkNodes(root *gotreesitter.Node, visit func(node *gotreesitter.Node)) {
	gotreesitter.Walk(root, func(node *gotreesitter.Node, depth int) gotreesitter.WalkAction {
		visit(node)
		return gotreesitter.WalkContinue
	})
}

// functionNodeTypes are the node types each grammar declares a function by. A grammar is left out when its kinds
// share no name with the generic ones below.
var functionNodeTypes = map[string][]string{
	"go":         {"function_declaration", "method_declaration"},
	"typescript": {"function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "function_expression"},
	"tsx":        {"function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "function_expression"},
	"javascript": {"function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "function_expression"},
	"python":     {"function_definition"},
	"rust":       {"function_item"},
	"java":       {"method_declaration", "constructor_declaration"},
	"c":          {"function_definition"},
	"cpp":        {"function_definition"},
	"c_sharp":    {"method_declaration", "constructor_declaration", "local_function_statement"},
	"ruby":       {"method", "singleton_method"},
	"php":        {"function_definition", "method_declaration"},
}

// genericFunctionTypes are the function kinds the other grammars name.
var genericFunctionTypes = map[string]bool{
	"function": true, "function_declaration": true, "function_definition": true, "function_item": true,
	"function_expression": true, "local_function_declaration": true, "local_function_statement": true,
	"method": true, "method_declaration": true, "method_definition": true, "singleton_method": true,
	"constructor_declaration": true, "compact_constructor_declaration": true, "arrow_function": true,
	"lambda_expression": true, "function_signature": true,
}

// assignmentNodeTypes are the node types that give an unnamed function the name it is assigned to.
var assignmentNodeTypes = map[string]bool{
	"variable_declarator": true, "assignment_expression": true, "assignment": true, "pair": true,
	"field_definition": true, "property_definition": true, "field_declaration": true,
}

// decisionNodeTypes are the node types that make a function decide, over the grammars the scan reads.
var decisionNodeTypes = map[string]bool{
	"if_statement": true, "elif_clause": true, "if_expression": true,
	"for_statement": true, "for_in_statement": true, "for_of_statement": true, "for_expression": true,
	"foreach_statement": true, "for_each_statement": true,
	"while_statement": true, "do_statement": true, "while_expression": true,
	"switch_case": true, "case_clause": true, "case_statement": true, "switch_section": true,
	"match_arm": true, "expression_case": true, "type_case": true, "communication_case": true, "default_case": true,
	"enhanced_for_statement": true, "switch_block_statement_group": true,
	"catch_clause": true, "except_clause": true,
	"conditional_expression": true, "ternary_expression": true,
}

// operatorNodeTypes are the node types a boolean operator can be read from.
var operatorNodeTypes = map[string]bool{
	"binary_expression": true, "binary": true, "boolean_operator": true, "boolean_expression": true,
}

// booleanOperators are the operators that join two conditions, as each language writes them.
var booleanOperators = map[string]bool{
	"&&": true, "||": true, "??": true, "and": true, "or": true, "andalso": true, "orelse": true,
}

// markupNodeTypes are the node types that hold markup rather than code, whichever language writes it.
var markupNodeTypes = map[string]bool{
	"template_string": true, "jsx_element": true, "jsx_self_closing_element": true, "jsx_fragment": true,
	"heredoc_body": true,
}

// blockNodeTypes are the node types that hold statements, over the grammars the scan reads.
var blockNodeTypes = map[string]bool{
	"block": true, "statement_block": true, "compound_statement": true, "body_statement": true,
	"block_statement": true, "do_block": true, "match_block": true,
}

// parameterListNodeTypes are the node types that hold a function's parameters.
var parameterListNodeTypes = map[string]bool{
	"parameters": true, "formal_parameters": true, "parameter_list": true, "method_parameters": true,
	"function_parameters": true, "parameter_list_declaration": true, "lambda_parameters": true,
}
