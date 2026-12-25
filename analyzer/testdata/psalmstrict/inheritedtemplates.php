<?php

namespace PsalmStrict\InheritedTemplates;

/**
 * @template TKey of array-key
 * @template TValue
 */
interface Items
{
    /** @return array<TKey, TValue> */
    public function all();

    /** @param callable(TValue): mixed $callback */
    public function each(callable $callback): void;

    /** @param callable(TValue): mixed $callback */
    public function pass(callable $callback): void;

    /**
     * @template TMade
     *
     * @param callable(TValue): TMade $callback
     *
     * @return array<TKey, TMade>
     */
    public function map(callable $callback): array;
}

/**
 * @template TKey of array-key
 * @template TValue
 *
 * @implements Items<TKey, TValue>
 */
abstract class Untyped implements Items
{
    /** @return array */
    abstract public function all();

    /** @param callable($this): mixed $callback */
    abstract public function each(callable $callback): void;
}

/**
 * @template TKey of array-key
 * @template TValue
 *
 * @implements Items<TKey, TValue>
 */
abstract class Typed implements Items
{
    /** @return array<TKey, mixed> */
    abstract public function all();

    /** @param callable(TValue): mixed $callback */
    abstract public function each(callable $callback): void;

    /**
     * @template TBuilt
     *
     * @param callable(TValue): TBuilt $callback
     *
     * @return array<TKey, TBuilt>
     */
    abstract public function map(callable $callback): array;
}
