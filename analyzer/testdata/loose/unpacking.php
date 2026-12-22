<?php

namespace App\Loose\Unpacking;

final class Plain
{
}

class Open
{
}

final class Target
{
    public function __construct(int ...$values)
    {
    }

    public function many(int ...$values): void
    {
    }

    public static function all(int ...$values): void
    {
    }
}

function spread(int ...$values): void
{
}

function fixed(int $first, int $second = 1): void
{
}

/**
 * @template T
 * @template TB of int
 * @template TO of object
 * @template TA of array<int>
 * @param T $t
 * @param TB $tb
 * @param TO $to
 * @param TA $ta
 * @param array<int> $a
 * @param array<int>|int $ai
 * @param array<int>|null $an
 * @param iterable<int> $it
 * @param array<int>|false $af
 * @param mixed $dm
 * @param array{} $e
 * @param array{}|null $en
 * @param array{a?: int} $op
 * @param array{}|int $ei
 * @param array{}|array<int> $ea
 * @param list<never> $ln
 */
function unpack($t, $tb, $to, $ta, $a, $ai, $an, $it, $af, $dm, mixed $nm, $im, int $i, ?int $ni, string $s, Plain $p, Open $o, object $ob, \Traversable $tr, $e, $en, $op, $ei, $ea, $ln, \Closure $c): void
{
    $x = [...$t];
    $x = [...$tb];
    $x = [...$to];
    $x = [...$ta];
    $x = [...$a];
    $x = [...$ai];
    $x = [...$an];
    $x = [...$it];
    $x = [...$af];
    $x = [...$dm];
    $x = [...$nm];
    $x = [...$im];
    $x = [...$i];
    $x = [...$ni];
    $x = [...$s];
    $x = [...$p];
    $x = [...$o];
    $x = [...$ob];
    $x = [...$tr];
    $x = [...null];
    $x = [...$i, ...$nm, ...$s];
    $x = [...$c];
    spread(...$t);
    spread(...$tb);
    spread(...$to);
    spread(...$ta);
    spread(...$a);
    spread(...$ai);
    spread(...$an);
    spread(...$it);
    spread(...$af);
    spread(...$dm);
    spread(...$nm);
    spread(...$im);
    spread(...$i);
    spread(...$ni);
    spread(...$s);
    spread(...$p);
    spread(...$o);
    spread(...$ob);
    spread(...$tr);
    spread(...null);
    spread(1, ...$i);
    spread(1, ...$nm);
    fixed($i, ...$nm);
    new Target(...$i);
    new Target(...$nm);
    (new Target(1))->many(...$i);
    Target::all(...$nm);
    strlen(...$i);
    $c(...$i);
    $c(...$nm);
    max(...$nm);
    sprintf('%s', ...$nm);
    $im->foo(...$i);
    $last = fn (int ...$rest): int => 1;
    $last(...$i);
}
