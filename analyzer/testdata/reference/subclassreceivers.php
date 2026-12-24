<?php
namespace Subclassreceivers;
use function PHPStan\dumpType;

/** @template TValue */
interface Promised
{
    /** @return Promised<TValue> */
    public function then(): Promised;
}

/**
 * @template TValue
 * @implements Promised<TValue>
 */
final class Fulfilled implements Promised
{
    /** @return self<TValue> */
    public function then(): Promised { return $this; }
}

class Base
{
    public function name(): string { return ''; }
}

final class Child extends Base
{
    public function name(): string { return 'child'; }
}

/**
 * @param Fulfilled<int>|Promised<string> $apart
 * @param Fulfilled<int>|Promised<int> $same
 */
function receivers($apart, $same, Child|Base $plain): void
{
    dumpType($apart->then());
    dumpType($same->then());
    dumpType($plain->name());
}
