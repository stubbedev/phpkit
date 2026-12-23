<?php

$disabled = array_flip(explode(',', ini_get('disable_functions')));
while (($line = fgets(STDIN)) !== false) {
    [$kind, $name] = explode("\t", rtrim($line, "\n"));
    $present = match ($kind) {
        'function' => function_exists($name) || isset($disabled[$name]),
        'class' => class_exists($name) || interface_exists($name) || trait_exists($name),
        'method' => method_exists(...explode('::', $name)),
        'constant' => defined($name),
    };
    if (!$present) {
        echo $kind, ' ', $name, "\n";
    }
}
