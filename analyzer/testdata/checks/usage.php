<?php

namespace Checks\Usage;

/** @deprecated */
class Old
{
    /** @deprecated */
    public const LEGACY = 1;

    /** @deprecated */
    public int $count = 0;

    /** @deprecated */
    public function run(): void
    {
    }
}

/** @deprecated */
function retired(): void
{
}

/** @internal */
function hidden(): int
{
    return 1;
}

function log(string $message): void
{
}

/** @pure */
function compute(int $x): int
{
    log('computing');
    return $x + hidden();
}

function uses(Old $old): void
{
    new Old();
    $old->run();
    echo $old->count;
    echo Old::LEGACY;
    retired();
}

/** @pure-unless-callable-is-impure $callback */
function each(callable $callback): void
{
}

/** @pure-unless-parameter-passed $sink */
function emit(int $value, ?string $sink = null): void
{
}

/**
 * @pure
 * @param pure-callable $pure
 */
function conditional(int $x, callable $pure, callable $any): int
{
    each($pure);
    each($any);
    emit($x);
    emit($x, 'sink');
    return $x;
}

/** @pure */
function deferred(int $x): \Closure
{
    $later = fn (): int => $x + hidden();
    return function () use ($later): void {
        log('deferred');
        $later();
    };
}

final class Inert
{
}

final class Assigning
{
    public function __construct(public int $x)
    {
    }
}

function constructedArguments(): void
{
    array_flip([new Inert()]);
    count([new \stdClass(), new \Exception('x')]);
    count([new Assigning(1)]);
    count([new \ArrayObject([])]);
}

/** @deprecated */
#[\Attribute]
class OldMark
{
}

/** @internal */
#[\Attribute]
class InnerMark
{
}

#[OldMark]
#[InnerMark]
#[\ChecksOther\InnerMark]
class Marked
{
}

namespace ChecksOther;

/** @internal */
#[\Attribute]
class InnerMark
{
}

/** @deprecated */
interface Former
{
}

interface Present extends \Countable
{
}

class Inheriting extends \Checks\Usage\Old
{
}

class Implementing implements Present, Former
{
    public function count(): int
    {
        return 0;
    }
}

interface Extending extends Former
{
}

final class Current implements Present
{
    public function count(): int
    {
        return 1;
    }
}

enum Listed: string implements Former
{
    case One = 'one';
}
