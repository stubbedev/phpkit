<?php

namespace RuledOutClasses;

class A
{
    public ?string $id = null;
}

class M extends A
{
}

class N extends A
{
}

function s1(A $r): int
{
    if ($r instanceof M) {
        return 1;
    }
    if ($r instanceof M) {
        return 2;
    }

    return 3;
}

function s2(A $l, A $r): int
{
    if ($l instanceof M || $r instanceof M) {
        return 1;
    }
    if ($r instanceof M) {
        return 2;
    }

    return 3;
}

function s3(A $r, string $s): int
{
    if ($r instanceof M) {
        return 1;
    }
    if (($r instanceof N && $s === 'a') || $r instanceof M) {
        return 2;
    }

    return 3;
}

/** @param list<A> $as */
function i1(array $as): int
{
    foreach ($as as $c) {
        if ($c instanceof M && !str_ends_with($c->id ?? '', 'x')) {
            continue;
        }
        if (!$c instanceof M || $c->id === null) {
            continue;
        }

        return 2;
    }

    return 1;
}

function i2(A $c): int
{
    if ($c instanceof M && !str_ends_with($c->id ?? '', 'x')) {
        return 0;
    }
    if (!$c instanceof M) {
        return 1;
    }

    return $c->id === null ? 1 : 2;
}

function reassigned(A $r, A $q): int
{
    if ($r instanceof M) {
        return 1;
    }
    $r = $q;

    return $r instanceof M ? 2 : 3;
}

/** @param list<A> $ps */
function looped(array $ps): int
{
    $n = 0;
    foreach ($ps as $p) {
        if ($p instanceof M) {
            continue;
        }
        $n++;
    }
    foreach ($ps as $p) {
        if ($p instanceof M) {
            return $n;
        }
    }

    return 0;
}

class H
{
    public ?A $p = null;

    public function change(): void
    {
        $this->p = new M();
    }

    public function held(): int
    {
        if ($this->p instanceof M) {
            return 1;
        }
        $this->change();

        return $this->p instanceof M ? 2 : 3;
    }

    public function refers(A $x): int
    {
        if ($x instanceof M) {
            return 1;
        }
        $y = &$x;
        $y = new M();

        return $x instanceof M ? 2 : 3;
    }
}

class I extends A
{
}
class IR extends I
{
}
class S extends A
{
}
class LS extends S
{
}

function both(A $l, A $r): int
{
    if (($l instanceof IR && $r instanceof I) || ($l instanceof I && $r instanceof IR)) {
        return 0;
    }
    if ($l instanceof I && $r instanceof I) {
        return $l instanceof IR ? 1 : ($r instanceof IR ? 2 : 3);
    }

    return 4;
}

function either(A $l, bool $b): int
{
    if ($l instanceof IR && $b) {
        return 0;
    }
    if ($b) {
        return $l instanceof IR ? 1 : 3;
    }

    return $l instanceof IR ? 4 : 5;
}

/** @phpstan-assert-if-true LS $a */
function isLiteral(A $a): bool
{
    return $a instanceof LS && $a->id !== null;
}

/** @phpstan-assert-if-true =LS $a */
function isLiteralToo(A $a): bool
{
    return $a instanceof LS && $a->id !== null;
}

function asserted(A $a): int
{
    if (isLiteral($a)) {
        return 1;
    }
    if ($a instanceof S && !$a instanceof LS) {
        return 2;
    }

    return 3;
}

function assertedToo(A $a): int
{
    if (isLiteralToo($a)) {
        return 1;
    }
    if ($a instanceof S && !$a instanceof LS) {
        return 2;
    }

    return 3;
}

/** @template-covariant T as I|S */
abstract class Gen
{
    /** @var T */
    protected A $function;

    /** @param T $f */
    public function __construct(A $f)
    {
        $this->function = $f;
    }

    public function run(): int
    {
        if ($this->function instanceof I) {
            return 1;
        }

        return $this->function instanceof S ? 2 : 3;
    }

    public function sub(bool $b): int
    {
        if ($this instanceof Sub && $this->function instanceof LS) {
            return 1;
        } elseif ($this instanceof Sub && $this->function instanceof IR && $b) {
            return 2;
        }

        return 3;
    }

    public function known(): ?A
    {
        $f = $this->function instanceof S && $this->function->id !== null ? $this->function : null;
        if ($f !== null) {
            echo 1;
        }
        if ($f !== null && $this->function instanceof S) {
            return null;
        }

        return $f;
    }
}

/** @extends Gen<IR|LS> */
final class Sub extends Gen
{
}

class T
{
    public string $v = '';
}

function flag(string|T $m): bool
{
    return $m !== '';
}

function swapped(string|T|null $m, int $n): int
{
    $var = false;
    $fq = null;
    if ($m) {
        if ($m instanceof T) {
            $fq = $m->v;
        }
        $var = flag($m);
    }
    if ($m instanceof T) {
        $fq = 'x';
    }
    if ($n > 1 && !$var) {
        echo 1;
    }
    if (($m === 'a' || $m === 'b') && $n > 3) {
        $n--;
    }

    return $m instanceof T ? $n : strlen((string) $fq);
}

class P extends A
{
    public ?string $params = null;
}

function ordered(A $a, A $b): ?string
{
    if ($a instanceof P || $b instanceof P) {
        [$c, $other] = $a instanceof P ? [$a, $b] : [$b, $a];

        return $c->params;
    }

    return null;
}

function second(A $a, A $b): ?string
{
    if (!$a instanceof P && !$b instanceof P) {
        return null;
    }
    if ($a instanceof P) {
        return $a->params;
    }

    return $b->params;
}
