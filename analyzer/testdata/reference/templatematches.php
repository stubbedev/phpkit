<?php

namespace TemplateMatches;

/**
 * @template T
 * @param T $value
 */
function unbound($value): int
{
    return match ($value) { 1 => 1, 2 => 3 };
}

/**
 * @template T of mixed
 * @param T $value
 */
function boundToMixed($value): int
{
    return match ($value) { 1 => 1, 'x' => 3 };
}

/**
 * @template T of int
 * @param T $value
 */
function boundToInt($value): int
{
    return match ($value) { 1 => 1, 2 => 3 };
}

/**
 * @template T of 1|2
 * @param T $value
 */
function covered($value): int
{
    return match ($value) { 1 => 1, 2 => 3 };
}

/**
 * @template T
 * @param T $value
 */
function defaulted($value): int
{
    return match ($value) { 1 => 1, default => 3 };
}

/**
 * @template T
 * @param T $value
 */
function caught($value): int
{
    try {
        return match ($value) { 1 => 1 };
    } catch (\UnhandledMatchError) {
        return 2;
    }
}

/**
 * @template T
 * @param T $value
 * @throws \UnhandledMatchError
 */
function tagged($value): int
{
    return match ($value) { 1 => 1 };
}

/**
 * @template T
 * @param T|null $value
 */
function orNull($value): int
{
    return match ($value) { 1 => 1, null => 2 };
}

/**
 * @template T
 * @param T $value
 */
function narrowed($value): int
{
    if ($value !== 1 && $value !== 2) {
        return 0;
    }
    return match ($value) { 1 => 1, 2 => 2 };
}

/**
 * @template T
 * @param T $value
 */
function narrowedToInt($value): int
{
    if (!is_int($value)) {
        return 0;
    }
    return match ($value) { 1 => 1, 2 => 2 };
}

/**
 * @template T
 * @param T $value
 */
function withoutNull($value): int
{
    if ($value === null) {
        return 0;
    }
    return match ($value) { 1 => 1, 2 => 2 };
}

/** @template T */
class Box
{
    /** @var T */
    public $held;

    /** @param T $value */
    public function __construct($value) { $this->held = $value; }

    /** @param T $value */
    public function given($value): int { return match ($value) { 1 => 1 }; }

    public function held(): int { return match ($this->held) { 1 => 1 }; }
}

/** @param Box<int> $box */
function ofBox(Box $box): int { return match ($box->held) { 1 => 1 }; }
