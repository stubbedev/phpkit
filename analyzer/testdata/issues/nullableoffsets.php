<?php

namespace App\NullableOffsets;

/** @param \ArrayAccess<int, int> $aa
 * @param int|array<int> $ia
 * @param array<int>|null $an
 * @param list<int>|int|null $lin */
function nullableOffsets(?int $n, ?float $f, ?bool $b, int|bool $ib, \ArrayAccess $aa, $ia, $an, $lin, ?string $s, ?\stdClass $o, null $z, int|\stdClass $io, ?\Countable $c, int $i, ?int $n2, ?int $n3, int|null|bool $nb): void {
    echo $n[1];
    echo $f[1];
    echo $b[1];
    echo $ib[1];
    echo $aa[0][1];
    echo $ia[1];
    echo $an[1];
    echo $lin[1];
    echo $s[1];
    echo $s['x'];
    echo $o[1];
    echo $z[1];
    echo $io[1];
    echo $c[1];
    echo $i[1];
    echo $n[1][2];
    echo $n['a'] ?? 1;
    echo isset($n['a']);
    $n[1] = 3;
    $n2[1][2] = 3;
    $n3[] = 3;
    $aa[0][1] = 3;
    $aa[0][] = 3;
    echo $nb[$i];
    unset($nb[$i]);
}
