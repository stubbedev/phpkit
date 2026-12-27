<?php

namespace Reference\ValuesOfIterables;

/** @template T of iterable<mixed>|int */
final class Steps
{
    /** @param T $steps */
    public function __construct(private iterable|int $steps)
    {
    }

    /** @param \Closure((T is int ? int : value-of<T>)): void $step */
    public function run(\Closure $step): void
    {
        if (is_int($this->steps)) {
            $step(1);

            return;
        }
        foreach ($this->steps as $given) {
            $step($given);
        }
    }

    /** @param \Closure((T is int ? int : string)): void $step */
    public function wrong(\Closure $step): void
    {
        $step([]);
    }
}

/**
 * @param value-of<iterable<string, int>> $value
 * @param key-of<iterable<string, int>> $key
 */
function taking(int $value, string $key): void
{
    echo $value, $key;
}
/** @param \Closure(value-of<iterable<string, int>>, key-of<iterable<string, int>>): void $each */
function calling(\Closure $each): void
{
    $each(1, 'a');
    $each('a', 1);
}
