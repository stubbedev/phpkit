<?php
namespace DocumentedBranches;

/** @param int $x */
function whileLoop($x): int
{
    while (is_int($x)) {
        return $x;
    }
    return $x->length;
}

/** @param int $x */
function whileAfter($x): int
{
    while (!is_int($x)) {
        $x = $x->length;
    }
    return $x;
}

/** @param int $x */
function doLoop($x): int
{
    do {
        if ($x > 5) { return 1; }
    } while (is_int($x));
    return $x->length;
}

/** @param int $x */
function forLoop($x): int
{
    for (; is_int($x);) {
        return $x;
    }
    return $x->length;
}

/** @param non-empty-list<int> $xs */
function eachLoop(array $xs): int
{
    foreach ($xs as $x) {
        return 1;
    }
    return $xs->length;
}

/** @param non-empty-list<int> $xs */
function eachMissing(array $xs): int
{
    foreach ($xs as $x) {
        $last = 1;
    }
    return $last;
}

/** @param array{} $xs */
function eachEmpty(array $xs): int
{
    foreach ($xs as $x) {
        echo $x->foo;
    }
    return 1;
}

/** @param int $x */
function joinedIf($x): int
{
    $y = 1;
    if (!is_int($x)) {
        $y = 'text';
    }
    return $y;
}

/** @param int $x */
function joinedElse($x): int
{
    if (is_int($x)) {
        $y = 1;
    } else {
        $z = 1;
    }
    return $y;
}

/** @param int $x */
function ternary($x): int
{
    $y = is_int($x) ? 1 : 'text';
    return $y;
}

/** @param int $x */
function matched($x): int
{
    $y = match (true) { is_int($x) => 1, default => 'text' };
    return $y;
}

/** @param int $x */
function coalesce($x): int
{
    $y = $x ?? 'text';
    return $y;
}

/** @param int $x */
function short($x): int
{
    is_int($x) || $y = 'text';
    is_int($x) && $z = 1;
    return $z;
}

/** @param 'a'|'b' $x */
function switchJoined(string $x): int
{
    switch ($x) {
        case 'a':
            $y = 1;
            break;
        case 'b':
            $y = 2;
            break;
    }
    return $y;
}

/** @param 'a'|'b' $x */
function switchDefault(string $x): int
{
    switch ($x) {
        case 'a':
        case 'b':
            $y = 1;
            break;
        default:
            $y = 'text';
    }
    return $y;
}

/** @param 'a'|'b' $x */
function matchThrows(string $x): int
{
    return match ($x) { 'a' => 1, 'b' => 2 };
}

/** @param int $x */
function whileJoined($x): int
{
    $y = 1;
    while (!is_int($x)) {
        $y = 'text';
        break;
    }
    return $y;
}

/** @param positive-int $n */
function counted(int $n): int
{
    for ($i = 0; $i < $n; $i++) {
        $y = 1;
    }
    return $y;
}

/** @param positive-int $n */
function whileTrue(int $n): int
{
    while ($n > 0) {
        if ($n > 10) { return 1; }
        $n++;
    }
}

/** @param int $x */
function afterOnly($x): int
{
    if (!is_int($x)) {
        $x = 'text';
    }
    return $x;
}

/** @param int $x */
function operand($x): bool
{
    return is_int($x) || strlen($x->name) > 1 || $x->length > 1;
}

/** @param int $x */
function thrownInside($x): int
{
    if (!is_int($x)) {
        throw new \Error();
    }
    return $x;
}

function strays(string $x): int
{
    return thrownInside($x);
}

function nativeWhile(int $x): int
{
    while (is_int($x)) {
        return $x;
    }
    return $x->length;
}

function nativeJoined(int $x): int
{
    $y = 1;
    if (!is_int($x)) {
        $y = 'text';
    }
    return $y;
}

function nativeTernary(int $x): int
{
    $y = is_int($x) ? 1 : 'text';
    return $y;
}

function nativeOperand(int $x): bool
{
    return is_int($x) || strlen($x->name) > 1;
}

function nativeMatch(bool $x): int
{
    return match ($x) { true => 1, false => 2 };
}

function nativeEach(): int
{
    foreach ([1, 2] as $x) {
        $last = $x;
    }
    return $last;
}

/** @param int $x */
function keepsDocumented($x): int
{
    if (!is_int($x)) {
        echo 'other';
    }
    return $x;
}

/** @param 'a'|'b' $x */
function switchChecked(string $x): int
{
    switch ($x) {
        case 'a':
            $y = 1;
            break;
        case 'b':
            $y = 2;
            break;
        default:
            $y = 3;
    }
    return $y;
}

/** @param non-empty-list<int> $xs */
function eachSet(array $xs): int
{
    $last = 0;
    foreach ($xs as $x) {
        $last = $x;
    }
    return $last;
}
