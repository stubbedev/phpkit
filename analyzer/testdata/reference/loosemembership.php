<?php

namespace Loosemembership;

final class Nothing
{
}

function show(Nothing $type): void
{
}

/** @param list<string> $l
 * @param 'a'|'b'|'1' $u
 * @param array<int, 'x'|'y'> $h */
function f(string $s, int $i, ?string $n, mixed $m, bool $b, array $l, string $u, array $h, float $f, bool $strict): void
{
    if (in_array($s, ['of', 'the', 'à'])) {
        show($s);
        show(mb_strlen($s));
    }
    if (in_array($s, ['1', 'the'])) {
        show($s);
    }
    if (in_array($s, [1, 2])) {
        show($s);
    }
    if (in_array($i, [1, 2])) {
        show($i);
    }
    if (in_array($i, ['1', 'a'])) {
        show($i);
    }
    if (in_array($n, ['a', 'b'])) {
        show($n);
    }
    if (in_array($n, ['a', ''])) {
        show($n);
    }
    if (in_array($m, ['a', 'b'])) {
        show($m);
    }
    if (in_array($b, [0, 1])) {
        show($b);
    }
    if (in_array($b, ['a', 1])) {
        show($b);
    }
    if (in_array($s, $l)) {
        show($s);
        show($l);
    }
    if (in_array($u, ['a', 'c'])) {
        show($u);
    }
    if (in_array($s, $h)) {
        show($s);
        show($h);
    }
    if (in_array($s, $h, true)) {
        show($h);
    }
    if (in_array($f, [1, 2])) {
        show($f);
    }
    if (in_array($s, ['a', 'b'], $strict)) {
        show($s);
    }
    if (!in_array($s, ['a', 'b'])) {
        show($s);
    }
    if (!in_array($u, ['a'])) {
        show($u);
    }
}
