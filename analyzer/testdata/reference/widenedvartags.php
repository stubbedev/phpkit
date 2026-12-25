<?php

namespace Reference\WidenedVarTags;

interface Response {}

/** @template T */
interface Box {}

/** @template-covariant T */
interface Source {}

/** @template T = mixed */
interface Bag {}

/** @extends Box<string> */
interface Text extends Box {}

/**
 * @param Box<string> $strings
 * @param Box<string> $raw
 * @param Box<Box<string>> $nested
 * @param array<string, Box<int>> $items
 * @param Source<string> $source
 * @param Bag<string> $bag
 */
function widened($strings, $raw, $nested, $items, $source, $bag): void
{
    /** @var Box<mixed> $anything */
    $anything = $strings;
    /** @var Box $untold */
    $untold = $raw;
    /** @var Box<Box<mixed>> $inner */
    $inner = $nested;
    /** @var array<string, Box<mixed>> $each */
    $each = $items;
    /** @var Source<mixed> $read */
    $read = $source;
    /** @var Bag $defaulted */
    $defaulted = $bag;
    echo gettype([$anything, $untold, $inner, $each, $read, $defaulted]);
}

/**
 * @param Box<mixed> $anything
 * @param Box $raw
 * @param Bag $bag
 * @param Box<string|int> $scalars
 * @param array<string, Box<mixed>> $items
 * @param Box<mixed> $same
 */
function narrowed($anything, $raw, $bag, $scalars, $items, $same, Text $text): void
{
    /** @var Box<string> $strings */
    $strings = $anything;
    /** @var Box<string> $told */
    $told = $raw;
    /** @var Bag<string> $filled */
    $filled = $bag;
    /** @var Box<string> $some */
    $some = $scalars;
    /** @var array<string, Box<int>> $each */
    $each = $items;
    /** @var Box<mixed> $still */
    $still = $same;
    /** @var Text $itself */
    $itself = $text;
    echo gettype([$strings, $told, $filled, $some, $each, $still, $itself]);
}

/**
 * @template TValue = mixed
 * @template TReason = mixed
 */
interface Promise
{
    /**
     * @template TFulfilledValue = never
     * @template TFulfilledReason = never
     * @template TRejectedValue = never
     * @template TRejectedReason = never
     *
     * @param (callable(TValue): (TFulfilledValue|Promise<TFulfilledValue, TFulfilledReason>))|null $fulfilled
     * @param (callable(TReason): (TRejectedValue|Promise<TRejectedValue, TRejectedReason>))|null $rejected
     *
     * @return Promise<($fulfilled is null ? TValue : TFulfilledValue)|($rejected is null ? never : TRejectedValue), ($fulfilled is null ? never : TFulfilledReason|\Throwable)|($rejected is null ? TReason : TRejectedReason|\Throwable)>
     */
    public function then(?callable $fulfilled = null, ?callable $rejected = null): Promise;
}

/**
 * @template TValue = mixed
 * @template TReason = never
 *
 * @extends Promise<TValue, TReason>
 */
interface Fulfilled extends Promise {}

/**
 * @template TValue
 * @template TPromise of Promise<mixed, mixed> = Promise<mixed, mixed>
 *
 * @param TValue|TPromise $value
 *
 * @return ($value is Promise ? TPromise : Fulfilled<TValue, never>)
 */
function promiseFor($value): Promise
{
    throw new \LogicException();
}

/**
 * @template TReason
 * @template TValue = never
 * @template TPromise of Promise<mixed, mixed> = Promise<mixed, mixed>
 *
 * @param TReason|TPromise $reason
 *
 * @return ($reason is Promise ? TPromise : Promise<TValue, TReason>)
 */
function rejectionFor($reason): Promise
{
    throw new \LogicException();
}

final class Retry
{
    /** @param Promise<Response, mixed> $next */
    public function __construct(private Promise $next) {}

    /** @return Promise<mixed, mixed> */
    public function again(): Promise
    {
        /** @var Promise<mixed, mixed> */
        return $this->next;
    }

    /** @return Promise<Response, mixed> */
    public function untyped(callable $fulfilled, callable $rejected): Promise
    {
        /** @var Promise<Response, mixed> */
        return $this->next->then($fulfilled, $rejected);
    }

    /** @return Promise<Response, mixed> */
    public function rejectedAgain(mixed $value): Promise
    {
        $settled = promiseFor($value)->then(
            static fn ($held): ?Response => $held instanceof Response ? $held : null,
            static fn ($reason): Promise => rejectionFor($reason),
        );

        /** @var Promise<Response, mixed> $settled */
        return $settled;
    }
}
