<?php

$composer = dirname((new \ReflectionClass(\Composer\Autoload\ClassLoader::class))->getFileName());
$stubs = require $composer.'/autoload_classmap.php';

return str_ends_with($stubs['NoDiscard'], '/polyfill-php85/Resources/stubs/NoDiscard.php') && class_exists(\NoDiscard::class);
