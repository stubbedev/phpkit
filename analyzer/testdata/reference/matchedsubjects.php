<?php

namespace MatchedSubjects;

function matched(string $v): string
{
    if (preg_match('/^::[A-Za-z0-9]+$/', $v)) {
        $r = 'a' . $v;
        assert($r !== '');

        return $r;
    }
    $p = (string) preg_replace('/^\\\/', '', $v, 1);
    if (preg_match('/^[A-Za-z0-9_]+$/', $p)) {
        assert($p !== '');

        return $p;
    }

    return 'x';
}

function m1(string $v): int
{
    if (preg_match('/^[a-z]+$/', $v)) {
        return $v === '' ? 1 : 2;
    }
    if (preg_match('/^a/', $v) === 1 && $v === '') {
        return 3;
    }

    return 4;
}

function nullable(?string $v, int|string $w): int
{
    if (preg_match('/^a/', (string) $v)) {
        return $v === '' ? 1 : 2;
    }
    if (preg_match('/a*/', $v ?? 'b')) {
        return $v === '' ? 3 : 4;
    }

    return preg_match('/b/', $w) && $w === '' ? 5 : 6;
}
