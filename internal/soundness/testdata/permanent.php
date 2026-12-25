<?php
$names = [];
$optional = ['PHP_BUILD_PROVIDER', 'PHP_CLI_PROCESS_TITLE', 'STDIN', 'STDOUT', 'STDERR'];
$everywhere = '/^(?:(?:EXTR|SORT|CASE|COUNT|ARRAY_FILTER|CONNECTION|INI|PHP|M|ENT|STR_PAD|PATHINFO|SEEK|LOCK|FILE|PSFS|SCANDIR)_.*|INF|NAN|DIRECTORY_SEPARATOR|PATH_SEPARATOR)$/';
foreach (['Core', 'date', 'hash', 'json', 'lexbor', 'pcre', 'random', 'Reflection', 'SPL', 'standard', 'uri'] as $name) {
    $extension = new ReflectionExtension($name);
    foreach ($extension->getClassNames() as $class) {
        $names[] = 'class ' . strtolower($class);
    }
    foreach ($extension->getFunctions() as $function => $_) {
        $names[] = 'function ' . strtolower($function);
    }
    $constants = array_diff(array_keys($extension->getConstants()), $optional);
    foreach ($name === 'standard' ? preg_grep($everywhere, $constants) : $constants as $constant) {
        $names[] = 'constant ' . $constant;
    }
}
sort($names);
echo implode("\n", $names), "\n";
