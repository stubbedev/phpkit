<?php

declare(strict_types=1);

namespace CalledLambdas;

function refused(): void
{
    (function (int &$r): void {
        $r = 2;
    })($closure);
    (fn (int &$r) => $r = 2)($arrow);
    (function (int $first, string &...$rest): void {
        $rest = [];
    })(1, $second, $third);
    (function (int $first, int &$named): void {
        $named = $first;
    })(named: $byName, first: 1);
}

function accepted(): int
{
    (function (?int &$r): void {
        $r = 2;
    })($nullable);
    (function (&$r): void {
        $r = 2;
    })($untyped);
    (function (int &$r = null): void {
        $r = 2;
    })($implicit);
    (/** @param int $r */ function (&$r): void {
        $r = 2;
    })($documented);
    $given = 1;
    (function (int &$r): void {
        $r = 2;
    })($given);
    return $given;
}
