<?php

namespace StatedItems;

/** @param \ArrayIterator<int, string> $names */
function filtered(\ArrayIterator $names, callable $given, \Closure $closure): void
{
    echo \iterator_count(new \CallbackFilterIterator($names, $given));
    echo \iterator_count(new \CallbackFilterIterator($names, $closure));
}

/** @param \RecursiveArrayIterator<int, string> $names */
function filteredDeeply(\RecursiveArrayIterator $names, callable $given): void
{
    echo \iterator_count(new \RecursiveCallbackFilterIterator($names, $given));
}

/** @param array<string, callable> $given */
function replaced(array $given, callable $one, \Closure $other): void
{
    echo \json_encode(\preg_replace_callback_array($given, 'a'));
    echo \json_encode(\preg_replace_callback_array(['/a/' => $one, '/b/' => $other], 'a'));
}

/** @param \ArrayIterator<int, string> $names */
function told(\ArrayIterator $names): void
{
    echo \iterator_count(new \CallbackFilterIterator($names, static fn (string $name): bool => $name !== ''));
    echo \iterator_count(new \CallbackFilterIterator($names, static fn (string $name, int $at, \Iterator $all): bool => $at > 1 && $all->valid()));
}

/** @param array<string, callable(array<array-key, mixed>): string> $given */
function toldItems(array $given): void
{
    echo \json_encode(\preg_replace_callback_array($given, 'a'));
    echo \json_encode(\preg_replace_callback_array(['/a/' => static fn (array $found): string => (string) \count($found)], 'a'));
}
