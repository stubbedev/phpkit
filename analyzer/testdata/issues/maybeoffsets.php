<?php

namespace App\MaybeOffsets;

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

/**
 * @template T of object
 * @template S of Sealed
 * @template O of Open
 * @template I of int
 * @param T $t
 * @param S $s
 * @param O $o
 * @param I $i
 * @param iterable<int> $it
 * @param iterable<int>&Open $io
 * @param iterable<int>|null $in
 * @param array<int>|Open $ao
 * @param T|null $tn
 * @param array<int>|T $at
 * @param class-string $cs
 */
function probe($t, $s, $o, $i, iterable $it, $io, $in, $ao, callable $c, $tn, $at, object $obj, \Traversable $tr, \Closure $cl, Suit $e, $cs, ?Open $on): void
{
    var_dump(isset($t[1]));
    var_dump(isset($s[1]));
    var_dump(isset($o[1]));
    var_dump(isset($i[1]));
    var_dump(isset($it[1]));
    var_dump(isset($io[1]));
    var_dump(isset($in[1]));
    var_dump(isset($ao[1]));
    var_dump(isset($c[1]));
    var_dump(isset($tn[1]));
    var_dump(isset($at[1]));
    var_dump(isset($obj[1]));
    var_dump(isset($tr[1]));
    var_dump(isset($cl[1]));
    var_dump(isset($e[1]));
    var_dump(isset($cs[1]));
    var_dump(isset($on[1]));
    var_dump($it[1]);
    var_dump($t[1]);
    var_dump($o[1]);
    var_dump(empty($t[1]));
    var_dump($it[1] ?? 1);
    var_dump($obj[1]);
}
