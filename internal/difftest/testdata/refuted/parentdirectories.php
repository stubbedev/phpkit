<?php

use Symfony\Component\Finder\Iterator\VcsIgnoredFilterIterator;

$base = sys_get_temp_dir();
$iterator = new VcsIgnoredFilterIterator(new \ArrayIterator([]), $base);
$down = new \ReflectionMethod($iterator, 'parentDirectoriesDownwards');
$upTo = new \ReflectionMethod($iterator, 'parentDirectoriesUpTo');
$normalized = (new \ReflectionProperty($iterator, 'baseDir'))->getValue($iterator);
if (!$down->isPrivate() || !$upTo->isPrivate()) {
    return false;
}
foreach (['', '/a', '/a/b', '/a/b/c'] as $path) {
    $directories = $down->invoke($iterator, $normalized . $path);
    if (!array_is_list($directories) || count($directories) !== max(0, substr_count($path, '/')) || array_filter($directories, is_string(...)) !== $directories) {
        return false;
    }
}

return $down->invoke($iterator, '/elsewhere/a') === [] && array_is_list(array_reverse(array_filter(['a', '', 'b', '', 'c'])));
