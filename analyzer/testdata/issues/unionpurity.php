<?php

namespace App\UnionPurity;

final class A
{
    /** @phpstan-pure */
    public function m(): int { return 1; }
}

final class B
{
    /** @phpstan-pure */
    public function m(): int { return 2; }
}

final class C
{
    public function m(): int { echo 1; return 3; }
}

function f(A|B $ab, A|C $ac, ?A $na, ?A $nb, A $a): void
{
    $ab->m();
    $ac->m();
    $na->m();
    $nb?->m();
    $a->m();
}
