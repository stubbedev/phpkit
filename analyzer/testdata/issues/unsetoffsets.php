<?php

namespace App\UnsetOffsets;

final class Sealed
{
}

class Open
{
}

enum Suit
{
    case Hearts;
}

/** @implements \ArrayAccess<int, Open> */
class Ints implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetGet(mixed $offset): Open
    {
        return new Open();
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        echo 1;
    }

    public function offsetUnset(mixed $offset): void
    {
        echo 1;
    }
}

/**
 * @template T of int
 * @param array{a: int, b?: string} $sh
 * @param array<string, int> $si
 * @param list<int> $l
 * @param array<int, int> $ai
 * @param array{a: array{b: int}} $nested
 * @param int|string $is
 * @param int|array<int> $ia
 * @param T $t
 * @param iterable<int> $it
 * @param 'a'|'z' $az
 * @param array{a: int}|array{b: int} $u
 */
function drop(int $i, string $s, ?int $ni, $sh, $si, $l, $ai, $nested, $is, $ia, Sealed $se, Open $o, Ints $ints, object $ob, $t, $it, \Closure $c, Suit $e, $az, $u, mixed $m, bool $b, float $f): void
{
    $j = $i;
    unset($j[1]);
    $s1 = $s;
    unset($s1[1]);
    $s = 'prefix' . $s;
    unset($s['a']);
    unset($ni[1]);
    $x = $sh;
    unset($x['a']);
    $x = $sh;
    unset($x['b']);
    $x = $sh;
    unset($x['c']);
    $x = $si;
    unset($x['c']);
    $x = $si;
    unset($x[1]);
    $x = $l;
    unset($x[-1]);
    $x = $l;
    unset($x['a']);
    $x = $l;
    unset($x[5]);
    $x = $ai;
    unset($x['a']);
    $x = $nested;
    unset($x['a']['b']);
    $x = $nested;
    unset($x['a']['c']);
    $x = $nested;
    unset($x['c']['c']);
    $x = $nested;
    unset($x['a']['b']['c']);
    unset($is[1]);
    unset($ia[1]);
    $x = null;
    unset($x['a']);
    $x = [];
    unset($x['a']);
    unset($se[1]);
    unset($o[1]);
    unset($ints[1]);
    unset($ints['a']);
    unset($ob[1]);
    unset($t[1]);
    unset($it[1]);
    unset($c[1]);
    unset($e[1]);
    $x = $sh;
    unset($x[$az]);
    $x = $u;
    unset($x['a']);
    $x = $u;
    unset($x['c']);
    unset($m['a']);
    unset($b['a'], $f['a']);
    $x = $ai;
    unset($x[$i]);
    unset($x[$s]);
    unset($x['1']);

    $x = $sh;
    unset($x['a']);
    unset($x['a']);
    unset($i[1][2]);
    $x = $sh;
    unset($x['a'], $x['a']);
}

class Holder
{
    public int $count = 1;

    /** @var array{a: int} */
    public array $shape = ['a' => 1];

    public static int $total = 1;

    /** @return array{a: int} */
    public function made(): array
    {
        return ['a' => 1];
    }

    public function drop(): void
    {
        unset($this->count['a']);
        unset($this->shape['b']);
        unset(self::$total['a']);
        unset($this->made()['b']);
    }
}
