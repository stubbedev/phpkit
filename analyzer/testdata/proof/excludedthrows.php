<?php
namespace ExcludedThrows;

/** @throws \LogicException */
function fails(): int { throw new \LogicException(); }

function natively(int $x): int
{
    if (!is_int($x)) {
        throw new \LogicException();
    }
    return $x;
}

function nativelyCalled(int $x): int
{
    if (!is_int($x)) {
        return fails();
    }
    return $x;
}

function nativelyCoalesced(int $x): int { return $x ?? throw new \LogicException(); }
function nativelyCoalescedCall(int $x): int { return $x ?? fails(); }
function nativelyCoalescedAssign(int $x): int { $x ??= fails(); return $x; }
function nativelyTernary(int $x): int { return is_int($x) ? $x : fails(); }
function nativelyEither(int $x): int { is_int($x) || fails(); return $x; }
function nativelyMatched(int $x): int { return match (true) { is_int($x) => 1, default => throw new \LogicException() }; }

/** @param int $x */
function documented($x): int
{
    if (!is_int($x)) {
        throw new \LogicException();
    }
    return $x;
}

/** @param int $x */
function documentedCoalesced($x): int { return $x ?? throw new \LogicException(); }

/** @param int $x */
function documentedTernary($x): int { return is_int($x) ? $x : fails(); }

/** @param int $x */
function documentedMatched($x): int { return match (true) { is_int($x) => 1, default => throw new \LogicException() }; }

/** @param int $x */
function promise($x): int
{
    if (!is_int($x)) {
        throw new \TypeError('an int is needed');
    }
    return $x;
}

/** @param int $x */
function promiseCoalesced($x): int { return $x ?? throw new \TypeError('an int is needed'); }

/** @param int $x */
function promiseTernary($x): int { return is_int($x) ? $x : throw new \TypeError('an int is needed'); }

/** @param int $x */
function promiseEither($x): int { is_int($x) || throw new \TypeError('an int is needed'); return $x; }

/** @param int $x */
function promiseMatched($x): int { return match (true) { is_int($x) => 1, default => throw new \TypeError('an int is needed') }; }

/** @param int $x */
function otherError($x): int { return $x ?? throw new \Error('an int is needed'); }

function possible(int|string $x): int { return is_int($x) ? $x : throw new \TypeError('an int is needed'); }

class Prepared
{
    private int $size;
    private int $held = 1;

    public function __construct() { $this->size = 1; }
    public function size(): int { return $this->size ?? throw new \LogicException(); }
    public function held(): int { return $this->held ?? throw new \LogicException(); }
}

final class Sealed
{
    private int $size;

    public function __construct() { $this->size = 1; }
    public function size(): int { return $this->size ?? throw new \LogicException(); }
}

/** @param array<int|string> $all */
function lastArm(array $all): void
{
    foreach ($all as $one) {
        echo match (true) {
            is_int($one) => 1,
            is_string($one) => 2,
            default => throw new \LogicException(),
        };
    }
}
