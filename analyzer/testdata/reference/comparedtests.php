<?php

namespace ComparedTests;

use function PHPStan\dumpType;

function conjunction(mixed $m): void
{
    if ((is_array($m) && array_is_list($m)) === true) {
        dumpType($m);
    }
    if ((is_array($m) && array_is_list($m)) !== true) {
        return;
    }
    dumpType($m);
}

function comparison(?string $s, int|string $u): void
{
    if (($s !== null) === true) {
        dumpType($s);
    } else {
        dumpType($s);
    }
    if (false === ($s === null)) {
        dumpType($s);
    }
    if ((!is_int($u)) == true) {
        dumpType($u);
    }
}

/** @param array{a?: int, b: ?int} $a */
function setness(array $a, ?int $i, ?string $s): void
{
    if (isset($a['a']) === true) {
        dumpType($a);
    }
    if (empty($i) === false) {
        dumpType($i);
    }
    if (((bool) $s) === true) {
        dumpType($s);
    }
    if (($i !== null || $s !== null) === false) {
        dumpType($i);
        dumpType($s);
    }
}

function untouched(?string $s, bool $b, ?int $i): void
{
    if (($s !== null) === $b) {
        dumpType($s);
    }
    if (($s !== null) === ($i !== null)) {
        dumpType($s);
    }
    if (($i ?? 0) === 0) {
        dumpType($i);
    }
}
