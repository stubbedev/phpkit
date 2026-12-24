<?php

namespace DecidedIsA;

class U
{
}
class N
{
}
class V extends U
{
}

/** @param class-string<U> $c */
function named(string $c, U $u, string $name, bool $b): void
{
    if (is_a($c, U::class, true)) {
        echo 1;
    }
    if (is_subclass_of($c, U::class, true)) {
        echo 1;
    }
    if (is_a($c, U::class)) {
        echo 1;
    }
    if (is_a($c, N::class, true)) {
        echo 1;
    }
    if (is_a(new U(), U::class)) {
        echo 1;
    }
    if (is_a($u, V::class)) {
        echo 1;
    }
    if (is_a($c, U::class, $b)) {
        echo 1;
    }
    if (is_a($name, U::class, true)) {
        echo 1;
    }
    if (is_a($u, $name)) {
        echo 1;
    }
    if (is_a($u, N::class)) {
        echo 1;
    }
}
