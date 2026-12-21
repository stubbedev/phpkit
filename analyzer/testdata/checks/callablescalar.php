<?php

namespace Checks\CallableScalar;

function text(string $s): void
{
}

function count(?int $n): void
{
}

/** @param callable(int): void $c */
function typed(callable $c): void
{
}

function passes(callable $c): void
{
    text($c);
    count($c);
    typed($c);
}
