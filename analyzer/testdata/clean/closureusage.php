<?php

namespace Clean\ClosureUsage;

function invokedWithInt(): void
{
    $f = function ($x) {
        return $x->foo();
    };
    $f(1);
}
