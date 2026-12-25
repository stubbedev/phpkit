<?php

namespace ImpossibleCases;

use function PHPStan\dumpType;

class Counter
{
    public int $n = 1;
}

/** @param 'a'|'b' $x */
function strings(string $x, \DateTimeImmutable $d): void
{
    switch ($x) {
        case 'c':
            dumpType($x);
            break;
        case 'a':
            dumpType($x);
            break;
        case 1:
            dumpType($x);
            break;
        default:
            dumpType($x);
    }
    switch ($d) {
        case null:
            dumpType($d);
            break;
        default:
            dumpType($d);
    }
}

/** @param 1|2 $n */
function ints(int $n, bool $b, Counter $c): void
{
    switch ($n) {
        case 1:
        case 2:
            dumpType($n);
            break;
        default:
            dumpType($n);
    }
    switch ($n) {
        case 3:
            dumpType($n);
        case 1:
            dumpType($n);
            break;
        case 4:
            $n = 7;
            break;
    }
    dumpType($n);
    switch ($b) {
        case true:
            dumpType($b);
            break;
        case false:
            dumpType($b);
            break;
        case 1:
            dumpType($b);
            break;
    }
    dumpType($b);
    switch ($c->n) {
        case 'a':
            dumpType($c->n);
            break;
        case 1:
            dumpType($c->n);
            break;
    }
    dumpType($c->n);
}

function unknown(mixed $m, int $i): void
{
    switch ($m) {
        case 1:
            dumpType($m);
            break;
    }
    switch ($i) {
        case 1:
            dumpType($i);
            break;
        case 1.5:
            dumpType($i);
            break;
    }
}

final class Silent
{
}

function numbers(int $i, int $b, ?int $n, float $f): void
{
    switch ($i) {
        case '1.5':
            dumpType($i);
            break;
        case NAN:
            dumpType($i);
            break;
        case 2.0:
            dumpType($i);
            break;
        case 1e30:
            dumpType($i);
            break;
        default:
            dumpType($i);
    }
    switch ($i + $b) {
        case 1e30:
            dumpType($b);
            break;
    }
    if ($i == 1.5 || $n == 0.5) {
        echo 'never';
    }
    if ($i != 1.5) {
        echo 'always';
    }
    if ($i == $f) {
        echo 'whole';
    }
    if (in_array($i, [1.5, 2])) {
        dumpType($i);
    }
}

function objects(\DateTimeImmutable $date, Silent $silent, Silent|Counter|null $either, \GMP $number, \Countable&\Stringable $text, object $any): void
{
    switch ($date) {
        case 'x':
            dumpType($date);
            break;
        case 1:
            dumpType($date);
            break;
        default:
            dumpType($date);
    }
    switch ($silent) {
        case 'x':
            dumpType($silent);
            break;
        case 1:
            dumpType($silent);
            break;
    }
    if ($silent == 'x') {
        echo 'never';
    }
    if ($either == 'x') {
        dumpType($either);
    }
    if ($either == '') {
        dumpType($either);
    }
    if ($number == '5') {
        dumpType($number);
    }
    if ($text == '5') {
        dumpType($text);
    }
    if ($any == '5') {
        dumpType($any);
    }
}
