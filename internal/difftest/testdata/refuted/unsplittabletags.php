<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

/** @method int split(int $a) Says something. */
interface UnsplittableTags {}

eval('/** @method int nested' . str_repeat('(', 500) . str_repeat(')', 500) . ' */ interface NestedTags {}');

$parse = new ReflectionMethod(DebugClassLoader::class, 'parsePhpDoc');
$loader = new DebugClassLoader(static function (): void {});
$tags = static fn (string $class): array => $parse->invoke($loader, new ReflectionClass($class))['method'];
$split = $tags(UnsplittableTags::class) === ['split' => [false, 'int', '(int $a)', 'Says something.']];

$limit = ini_set('pcre.backtrack_limit', '400');
$jit = ini_set('pcre.jit', '0');
set_error_handler(static fn (): bool => true);
try {
    $unsplit = $tags(NestedTags::class);
} finally {
    restore_error_handler();
    ini_set('pcre.backtrack_limit', $limit);
    ini_set('pcre.jit', $jit);
}

return $split && $unsplit === [];
