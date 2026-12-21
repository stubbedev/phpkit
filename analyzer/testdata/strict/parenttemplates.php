<?php

namespace ParentTemplates;

/** @template T */
abstract class Values
{
    /** @param array<array-key, T> $data */
    public function __construct(protected array $data = [])
    {
    }

    /** @return array<array-key, T> */
    public function all(): array
    {
        return $this->data;
    }
}

/**
 * @template K of array-key
 * @template T
 * @extends Values<T>
 */
abstract class Map extends Values
{
    /** @param array<K, T> $data */
    public function __construct(array $data = [])
    {
        parent::__construct($data);
    }

    /** @return array<array-key, T> */
    public function all(): array
    {
        return parent::all();
    }

    /** @return array<K, K> */
    public function keys(): array
    {
        return parent::all();
    }
}
