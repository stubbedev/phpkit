<?php

namespace ObjectClassNames;

class A
{
}
final class F extends A
{
}
class G extends A
{
}
final class H
{
}
interface I
{
}

function direct(F $f, G $g, A $a, I $i): void
{
    if ($f::class !== G::class) {
        echo 1;
    }
    if ($f::class === F::class) {
        echo 1;
    }
    if ($g::class === F::class) {
        echo 1;
    }
    if ($g::class === G::class) {
        echo 1;
    }
    if ($g::class === A::class) {
        echo 1;
    }
    if ($a::class === G::class) {
        echo 1;
    }
    if ($i::class === F::class) {
        echo 1;
    }
    if ($i::class === I::class) {
        echo 1;
    }
    if (get_class($f) === F::class) {
        echo 1;
    }
    if ($g::class === H::class) {
        echo 1;
    }
}

/** @param class-string<F> $f */
function strings(string $f): void
{
    if ($f === F::class) {
        echo 1;
    }
    if ($f === G::class) {
        echo 1;
    }
}

