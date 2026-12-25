<?php

use Symfony\Component\Finder\Iterator\FilenameFilterIterator;
use Symfony\Component\Finder\Iterator\MultiplePcreFilterIterator;

$files = new ArrayIterator(['a' => new SplFileInfo('a.php'), 'b' => new SplFileInfo('b.txt')]);
$parameter = (new ReflectionMethod(MultiplePcreFilterIterator::class, '__construct'))->getParameters()[0];

return (string) $parameter->getType() === 'Iterator'
    && is_subclass_of('Iterator', 'Traversable')
    && array_keys(iterator_to_array(new FilenameFilterIterator($files, ['*.php'], []))) === ['a'];
