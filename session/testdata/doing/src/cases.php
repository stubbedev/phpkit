<?php

namespace App;

function locals(int $i, string $s, float $f, array $list, ?int $n, $any): void
{
    $a = 1;
    $b = $i + 1;
    $a = 2;
    $c = $i % 3;
    $d = $i % $b;
    $e = "$s $i";
    $e = "$f";
    $e = $s . $any;
    $g = $n ?? 3;
    $h = $list['a'] ?? null;
    $h = $list['a'];
    $k = [1, 2][1];
    $a += $b;
    $s .= 'x';
    $a++;
    $x = $undefined;
    $y = strlen($s);
    $y = time();
    $y = hex2bin($s);
    $y = count($list);
    $y = intdiv($i, $n ?? 1);
    $z = $i == $n;
    $z = $any == 1;
    $z = !$any;
    $z = fn() => $a + $i;
    $z = function () use (&$a) { return $a; };
    $b = 7;
}

function shares(int &$given, int $plain): void
{
    $own = 1;
    $given = 2;
    $alias = &$own;
    $own = 3;
    $plain = 4;
    static $kept = 0;
    $kept++;
    $_GET['x'] = 1;
}

function objects(Quiet $q, Quiet $other, Magic $m, ?Quiet $maybe): void
{
    $a = $q->n;
    $b = $q->given;
    $c = $q->late;
    $q->n = 1;
    $q->any = 2;
    $q->n = $a;
    $d = $q->n();
    $q->bump();
    $d = $q->half(3);
    $d = $q->twice(3);
    $d = $q->old();
    $d = $maybe->n;
    $d = $maybe?->n;
    $e = $m->other;
    $e = $m->hooked;
    $e = "$m";
    $e = $m['x'];
    $m['x'] = 1;
    $f = new Quiet(1);
    $f = new Ended();
    $f = null;
    $g = Quiet::NAME;
    $g = Loud::NAME;
    $g = Loud::class;
    $g = Quiet::$count;
    Quiet::$count = 2;
    $h = $q instanceof Quiet;
    unset($h);
}

function leaves(int $i, array $all): iterable
{
    while ($i < 3) {
        $i++;
        break;
    }
    foreach ($all as $one) {
        if ($one) {
            continue;
        }
        echo 'one';
    }
    if ($i) {
        return [];
    }
    if ($i > 4) {
        throw new \LogicException();
    }
    try {
        $x = 1;
    } catch (\Exception $e) {
        $x = 2;
    }
    extract($all);
    $y = match ($i) { 1 => 2 };
    $y = match (true) { default => 2 };
    function inner() {}
    exit;
    yield 1;
}
