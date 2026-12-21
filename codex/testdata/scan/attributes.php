<?php

namespace Scan\Attributes;

#[\NoDiscard]
function mustUse(): int
{
    return 1;
}

#[\Deprecated]
function old(): void
{
}

#[\JetBrains\PhpStorm\Pure(true)]
function clock(): int
{
    return 1;
}

final class Locks
{
    #[\NoDiscard('the lock is released when the result is dropped')]
    public function acquire(): bool
    {
        return true;
    }
}

#[\Attribute(\Attribute::TARGET_CLASS)]
final class Collects
{
    public function __construct(public string $class, public int $limit = 0)
    {
    }
}

#[Collects(Locks::class, limit: 2), Collects(class: 'Scan\\Attributes\\Locks')]
#[\AllowDynamicProperties]
class Shelf
{
}

#[Collects(self::class)]
interface Stocked
{
}

#[Collects(Locks::class)]
trait Stocks
{
}

#[Collects(Locks::class)]
enum Stock
{
}

function anonymous(): object
{
    return new #[Collects(Locks::class)] class {
    };
}

final class LocksTest
{
    #[Collects(Locks::class)]
    public const LIMIT = 2, SPARE = 1;

    #[Collects(Locks::class, limit: 1)]
    public int $count = 0, $other = 1;

    public function __construct(#[\SensitiveParameter] public string $secret, #[\SensitiveParameter] string $plain)
    {
    }

    #[\PHPUnit\Framework\Attributes\Test]
    #[\PHPUnit\Framework\Attributes\DataProvider('cases')]
    public function acquires(): void
    {
    }
}

enum Level
{
    #[Collects(Locks::class)]
    case High;
}
