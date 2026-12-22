<?php

namespace StrictMixedArguments;

/**
 * @template X
 */
class Box
{
}

/**
 * @template X
 * @extends Box<X>
 */
class Sub extends Box
{
}

/**
 * @extends Box<mixed>
 */
class Loose extends Box
{
}

/**
 * @template-covariant X
 */
class Source
{
}

/**
 * @template K of array-key
 * @template V
 */
class Map
{
}

class Holder
{
    /** @var Box<int> */
    public $box;
}

/**
 * @param Box<int> $box
 * @param Source<int> $source
 * @param Map<string, int> $map
 * @param array<string, int> $array
 */
function typed($box, $source, $map, $array): void
{
}

/**
 * @param Box<mixed> $box
 * @param Source<mixed> $source
 * @param Map<string, mixed> $map
 * @param array<string, mixed> $array
 */
function anything($box, $source, $map, $array): void
{
}

/**
 * @template T
 */
class Generic
{
    /**
     * @param Box<T> $box
     * @param Map<string, T> $map
     */
    public function own($box, $map): void
    {
    }

    /**
     * @param Box<mixed> $box
     * @param Map<string, mixed> $map
     * @param Box<T> $own
     */
    public function run($box, $map, $own): void
    {
        $this->own($box, $map);
        $this->own($own, $map);
        anything($own, new Source(), $map, []);
    }
}

/**
 * @param Box<mixed> $box
 * @param Sub<mixed> $sub
 * @param Source<mixed> $source
 * @param Map<string, mixed> $map
 * @param array<string, mixed> $array
 * @param array<mixed, mixed> $keys
 */
function mixedGiven($box, $sub, Loose $loose, $source, $map, $array, $keys, Holder $holder): void
{
    typed($box, $source, $map, $array);
    typed($sub, $source, $map, $array);
    typed($loose, $source, $map, $array);
    anything($box, $source, $map, $array);
    anything($sub, $source, $map, $keys);
    anything($loose, $source, $map, $keys);
    $holder->box = $box;
    $holder->box = $loose;
}

/**
 * @param Box<int> $box
 * @param Sub<int> $sub
 * @param Source<int> $source
 * @param Map<string, int> $map
 * @param array<string, int> $array
 */
function typedGiven($box, $sub, $source, $map, $array): void
{
    typed($box, $source, $map, $array);
    typed($sub, $source, $map, $array);
    anything($box, $source, $map, $array);
    anything($sub, $source, $map, $array);
}

/**
 * @param callable(mixed): bool $callback
 */
function called(callable $callback): void
{
}

/**
 * @param list<string> $words
 */
function callbacks(array $words): void
{
    called(fn (string $word): bool => $word !== '');
    called(fn (mixed $word): bool => $word !== '');
    array_filter($words, fn (string $word): bool => $word !== '');
    array_map(fn (string $word, int $extra = 0): string => $word, $words);
    array_map('trim', $words);
}
