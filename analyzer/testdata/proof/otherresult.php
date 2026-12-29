<?php

namespace Proof\OtherResult;

/** @phpstan-assert-if-true string $value */
function text(mixed $value): bool
{
    return is_string($value);
}

/** @phpstan-assert-if-true string $value */
function longText(mixed $value): bool
{
    return is_string($value) && strlen($value) > 3;
}

/** @phpstan-assert-if-true =string $value */
function longTextOnly(mixed $value): bool
{
    return is_string($value) && strlen($value) > 3;
}

/** @phpstan-assert-if-true non-empty-string $value */
function filled(?string $value): bool
{
    return $value !== null && $value !== '';
}

/** @phpstan-assert-if-true int $value */
function whole(int|string $value): bool
{
    if (is_int($value)) {
        return true;
    }

    return false;
}

/** @phpstan-assert-if-true int $value */
function positive(int|string $value): bool
{
    if (is_int($value) && $value > 0) {
        return true;
    }

    return false;
}

/** @phpstan-assert-if-true !null $value */
function known(int|string|null $value): bool
{
    return $value !== null;
}

/** @phpstan-assert-if-true !null $value */
function truthy(int|string|null $value): bool
{
    return (bool) $value;
}

/** @phpstan-assert-if-false null $value */
function present(?int $value): bool
{
    return $value !== null;
}

/** @phpstan-assert-if-false null $value */
function presentAndOdd(?int $value): bool
{
    return $value === 1 || $value !== null || rand(0, 1) === 1;
}

final class Item
{
}

final class Box
{
    private ?Item $item = null;

    public function set(Item $item): void
    {
        $this->item = $item;
    }

    public function getItem(): ?Item
    {
        return $this->item;
    }

    /** @phpstan-assert-if-true Item $this->getItem() */
    public function hasItem(): bool
    {
        return $this->item !== null;
    }

    /** @phpstan-assert-if-true Item $this->item */
    public function mayHaveItem(): bool
    {
        return $this->item !== null && rand(0, 1) === 1;
    }
}

abstract class Size
{
    /** @phpstan-assert-if-true Known $this */
    public function isKnown(): bool
    {
        return false;
    }

    /** @phpstan-assert-if-true Large $this */
    public function isLarge(): bool
    {
        return false;
    }

    /** @phpstan-assert-if-true Forgetful $this */
    public function forgets(): bool
    {
        return false;
    }
}

class Known extends Size
{
    public function isKnown(): bool
    {
        return true;
    }
}

final class Large extends Known
{
    public function isLarge(): bool
    {
        return true;
    }
}

final class Forgetful extends Size
{
}
