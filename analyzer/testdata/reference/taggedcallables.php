<?php

namespace Reference\TaggedCallables;

/** @return callable(): mixed */
function anything(): callable
{
    return 'phpversion';
}

/** @return callable(): int */
function number(): callable
{
    return static fn (): int => 1;
}

function read(): void
{
    /** @var callable|int $handler */
    $handler = pcntl_signal_get_handler(2);
    /** @var string $name */
    $name = pcntl_signal_get_handler(2);
    /** @var callable $any */
    $any = anything();
    /** @var \Closure $closure */
    $closure = anything();
    /** @var callable $counted */
    $counted = number();
    /** @var \Closure $counter */
    $counter = number();
    echo gettype([$handler, $name, $any, $closure, $counted, $counter]);
}
