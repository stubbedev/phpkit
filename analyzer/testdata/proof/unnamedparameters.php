<?php

namespace UnnamedParameters;

/** @param \Closure(int, callable(int): string): string $call */
function calls(\Closure $call, callable $given): string
{
    return $call(1, $given) . $call(1, static fn (int $i): string => (string) $i);
}
