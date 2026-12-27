<?php

namespace Proof\InvokedClosures;

/** @param resource $handle */
function handed(\Closure $closure, $handle): void
{
    $closure->__invoke($handle, 1);
    fclose($handle);
}

/** @return \Generator<int, int> */
function numbers(): \Generator
{
    yield 1;
}

function traversed(\Closure $closure): int
{
    $numbers = numbers();
    $closure->__invoke($numbers);
    foreach ($numbers as $number) {
        return $number;
    }

    return 0;
}

function called(\Closure $closure): int
{
    $numbers = numbers();
    $closure($numbers);
    foreach ($numbers as $number) {
        return $number;
    }

    return 0;
}
