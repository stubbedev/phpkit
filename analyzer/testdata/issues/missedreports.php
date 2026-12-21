<?php

namespace MissedReports;

final class Fin
{
    public const LIST = [1, 2];
    public int $p = 0;
    public static int $s = 0;

    public function m(): void
    {
    }

    public static function sm(): void
    {
    }
}

function constants(): void
{
    /** @var iterable<string> $a */
    $a = Fin::LIST;
    /** @var iterable<string> */
    $b = [1, 2];
    /** @var iterable<int, int> $c */
    $c = Fin::LIST;
    echo count([$a, $b, $c]);
}

function access(Fin|int $p, ?int $n, ?Fin $o): void
{
    echo $p->p;
    $p->m();
    echo $n::$s;
    $n::sm();
    echo strlen($o::class);
}

function staticAccess(?int $n, int $i, null $z, int|string $is, int|Fin $if, string $str): void
{
    echo $n::$s;
    $n::sm();
    echo $i::$s;
    $i::sm();
    $z::sm();
    $is::sm();
    $if::sm();
    echo $if::$s;
    $str::sm();
}
