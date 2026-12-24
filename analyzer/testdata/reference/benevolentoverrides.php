<?php
namespace Benevolentoverrides;

/**
 * @template TKey of array-key
 * @template TValue
 */
interface E
{
    /** @param callable(E<int, TValue>): bool $callback */
    public function a(callable $callback): void;
    /** @param E<int, TValue> $x */
    public function b($x): void;
    /** @param callable(static<int, TValue>): bool $callback */
    public function c(callable $callback): void;
    /** @param callable(E<int, int>): bool $callback */
    public function d(callable $callback): void;
}

/**
 * @template TKey of array-key
 * @template TValue
 * @implements E<TKey, TValue>
 */
class C implements E
{
    /** @param callable(E<TKey, TValue>): bool $callback */
    public function a(callable $callback): void {}
    /** @param E<TKey, TValue> $x */
    public function b($x): void {}
    /** @param callable(static<TKey, TValue>): bool $callback */
    public function c(callable $callback): void {}
    /** @param callable(E<string, int>): bool $callback */
    public function d(callable $callback): void {}
}

/**
 * @template TKey of array-key
 * @template-covariant TValue
 */
interface Chunked
{
    /**
     * @param callable(TValue, TKey, static<int, TValue>): bool $callback
     * @return static<int, static<int, TValue>>
     */
    public function chunkWhile(callable $callback);
}

/**
 * @template TKey of array-key
 * @template-covariant TValue
 * @implements Chunked<TKey, TValue>
 */
class Chunks implements Chunked
{
    /**
     * @param callable(TValue, TKey, static<TKey, TValue>): bool $callback
     * @return static<int, static<TKey, TValue>>
     */
    public function chunkWhile(callable $callback)
    {
        throw new \Exception();
    }
}
