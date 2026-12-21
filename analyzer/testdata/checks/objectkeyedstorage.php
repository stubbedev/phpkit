<?php

namespace Checks\ObjectKeyedStorage;

class Obj
{
}

/**
 * @param \SplObjectStorage<Obj, int> $storage
 * @param \WeakMap<Obj, int> $map
 */
function offsets(\SplObjectStorage $storage, \WeakMap $map, Obj $obj, \stdClass $other): void
{
    $storage->offsetSet($obj, 1);
    $storage->offsetSet($other, 1);
    $storage->offsetSet($obj, 'a');
    $storage->offsetUnset($other);
    echo $storage->offsetExists($other) ? $storage->offsetGet($other) : 0;
    $map->offsetSet($obj, 1);
    $map->offsetSet($other, 1);
    $map->offsetSet($obj, 'a');
    $map->offsetUnset($other);
    echo $map->offsetExists($other) ? $map->offsetGet($other) : 0;
}
