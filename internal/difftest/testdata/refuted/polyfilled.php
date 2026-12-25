<?php

$composer = dirname((new \ReflectionClass(\Composer\Autoload\ClassLoader::class))->getFileName());
$stubs = require $composer.'/autoload_classmap.php';
$tokens = file_get_contents(dirname((new \ReflectionClass(\PhpParser\Lexer::class))->getFileName()).'/compatibility_tokens.php');

return str_ends_with($stubs['NoDiscard'], '/polyfill-php85/Resources/stubs/NoDiscard.php') && class_exists(\NoDiscard::class)
    && str_contains($tokens, "'T_PIPE'") && str_contains($tokens, "'T_VOID_CAST'") && is_int(\T_PIPE) && is_int(\T_VOID_CAST);
