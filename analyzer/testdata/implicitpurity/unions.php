<?php

namespace App\UnionReceivers;

final class A
{
    public function m(): int { return 1; }
}

final class B
{
    public function m(): int { return 2; }
}

final class C
{
    public function m(): int { echo 1; return 3; }
}

final class D
{
    public function viaUnion(A|B $ab): int { return $ab->m(); }
    public function viaNullable(?A $a): int { return $a?->m() ?? 0; }
    public function viaMixed(A|C $ac): int { return $ac->m(); }
}

function f(A|B $ab, A|C $ac, ?A $na, ?A $nb, D $d): void
{
    $ab->m();
    $ac->m();
    $na->m();
    $nb?->m();
    $d->viaUnion($ab);
    $d->viaNullable($na);
    $d->viaMixed($ac);
}
