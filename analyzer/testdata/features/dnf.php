<?php

namespace Features\Dnf;

use function PHPStan\dumpType;

interface A
{
    public function a(): int;
}

interface B
{
    public function b(): string;
}

final class Both implements A, B
{
    public function a(): int
    {
        return 1;
    }

    public function b(): string
    {
        return '';
    }
}

class OnlyA implements A
{
    public function a(): int
    {
        return 1;
    }
}

class Holder
{
    public (A&B)|null $p = null;

    public function f((A&B)|int $x): (A&B)|string
    {
        dumpType($x);
        if (is_int($x)) {
            dumpType($x);

            return 5;
        }
        dumpType($x);
        dumpType($x->a());
        dumpType($x->b());

        return $x;
    }
}

function calls(Holder $h, OnlyA $a): void
{
    $h->f(new Both());
    $h->f(new OnlyA());
    $h->f(5);
    $h->f('x');
    dumpType($h->f(1));
    dumpType($h->p);
    $h->p = $a;
    $h->p?->a();
    $h->p->a();
}

function pure(A&B $x): void
{
    dumpType($x);
    $x->c();
}

function trues(true $t, false $f, null $n): true
{
    dumpType($t);
    dumpType($f);
    dumpType($n);

    return false;
}
