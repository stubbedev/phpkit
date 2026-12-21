<?php

namespace App\ExcessDocTypes;

final class Plain
{
}

/** @template T */
final class Box
{
}

/**
 * @mixin Plain<int>
 * @phpstan-type Alias Plain<int>
 * @template U of Plain<int>
 * @template V = Box<int, int>
 */
class Host
{
    /** @phpstan-assert Plain<int> $value */
    public function asserts(mixed $value): void
    {
    }

    /** @phpstan-self-out Box<int, int> */
    public function selfOut(): void
    {
    }

    public function inline(): void
    {
        /** @var Plain<string> $made */
        $made = $this->make();
        echo \count([$made]);
    }

    public function make(): mixed
    {
        return null;
    }

    /** @template W of Box<int, int> */
    public function bounded(): void
    {
    }
}

/**
 * @mixin Plain<string>
 * @phpstan-type Hidden Plain<string>
 * @template T of Plain<string>
 */
trait Shared
{
}

final class User
{
    use Shared;
}

/** @template T of Plain<float> */
function bounded(): void
{
}

/** @phpstan-assert Plain<float> $value */
function asserts(mixed $value): void
{
}
