<?php

namespace RefusedValues;

/** @param array<mixed> $x */
function takesArray(array $x): void {}
/** @param iterable<mixed> $x */
function takesIterable(iterable $x): void {}
function takesCallable(callable $x): void {}
function takesDate(\DateTime $x): void {}
/** @param array<mixed>|null $x */
function takesNullable(?array $x): void {}
function takesString(string $x): void {}
/** @param string|array<mixed> $x */
function takesEither(string|array $x): void {}

class Taker
{
    /** @param array<mixed> $x */
    public static function named(array $x): void {}
    /** @param array<mixed> $x */
    public function open(array $x): void {}
    /** @param array<mixed> $x */
    final public function closed(array $x): void {}
    /** @param array<mixed> $x */
    private function own(array $x): void {}

    public function calls(mixed $private, mixed $open): void
    {
        $this->own($private);
        echo count($private);
        $this->open($open);
        echo count($open);
    }
}

function proven(mixed $array, mixed $iterable, mixed $callable, mixed $date, mixed $nullable): void
{
    takesArray($array);
    echo count($array);
    takesIterable($iterable);
    foreach ($iterable as $_) {
        echo 1;
    }
    takesCallable($callable);
    $callable();
    takesDate($date);
    echo $date->format('Y');
    takesNullable($nullable);
    if ($nullable !== null) {
        echo count($nullable);
    }
}

function methods(mixed $named, mixed $open, mixed $closed, Taker $taker): void
{
    Taker::named($named);
    echo count($named);
    $taker->open($open);
    echo count($open);
    $taker->closed($closed);
    echo count($closed);
}

function keptByCoercion(mixed $string, mixed $either): void
{
    takesString($string);
    echo $string . 'a';
    takesEither($either);
    echo $either;
}

function caught(mixed $value): void
{
    try {
        takesArray($value);
        echo count($value);
    } catch (\TypeError) {
        echo count($value);
    }
}

/** @param array<mixed>|null $value */
function caughtNull(?array $value): void
{
    try {
        takesArray($value);
        echo count($value);
    } catch (\TypeError) {
        echo count($value);
    }
}

function replaced(mixed $value, mixed $other): void
{
    takesArray($value, $value = $other);
    echo count($value);
}

function inBranch(mixed $value, bool $takes): void
{
    if ($takes) {
        takesArray($value);
    }
    echo count($value);
}

final class ArrayTaker
{
    /** @param array<mixed> $x */
    public function takes(array $x): void {}
}

final class TakesAny
{
    public function takes(mixed $x): void {}
}

function eitherReceiver(ArrayTaker|TakesAny $taker, mixed $value): void
{
    $taker->takes($value);
    echo count($value);
}

function maybeSkipped(?ArrayTaker $taker, mixed $value): void
{
    $taker?->takes($value);
    echo count($value);
}

function replacedByReference(mixed &$value): int
{
    $value = 'text';

    return 1;
}

function takesTwo(\DateTime $x, mixed $y): void {}

function writtenLater(mixed $stepped, mixed $referred): void
{
    takesTwo($stepped, [$stepped] = [1]);
    echo $stepped->format('Y');
    takesTwo($referred, replacedByReference($referred));
    echo $referred->format('Y');
}

function extractedLater(mixed $extracted): void
{
    takesTwo($extracted, extract(['extracted' => 1]));
    echo $extracted->format('Y');
}
