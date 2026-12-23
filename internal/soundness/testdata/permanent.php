<?php
$names = [];
foreach (['Core', 'date', 'hash', 'json', 'lexbor', 'pcre', 'random', 'Reflection', 'SPL', 'standard', 'uri'] as $name) {
    $extension = new ReflectionExtension($name);
    foreach ($extension->getClassNames() as $class) {
        $names[] = 'class ' . strtolower($class);
    }
    foreach ($extension->getFunctions() as $function => $_) {
        $names[] = 'function ' . strtolower($function);
    }
}
sort($names);
echo implode("\n", $names), "\n";
