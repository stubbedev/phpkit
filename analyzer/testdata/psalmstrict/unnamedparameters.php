<?php

namespace UnnamedParameters;

/**
 * @param \Closure(callable(int): string): string $unnamed
 * @param \Closure(callable(int): string $name): string $named
 * @param \Closure(int, callable(int): string): string $second
 */
function calls(\Closure $unnamed, \Closure $named, \Closure $second, callable $given): void
{
    $unnamed($given);
    $named($given);
    $second(1, $given);
    $second(1, static fn (int $i): string => (string) $i);
}
