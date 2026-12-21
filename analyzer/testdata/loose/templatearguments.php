<?php

namespace App\Loose\TemplateArguments;

/** @template K of array-key */
final class Keyed
{
}

/** @template-covariant V */
final class Produced
{
}

/** @template V */
final class Held
{
}

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Paginator
{
    /** @var Keyed<TKey> */
    private $keys;

    /** @var Produced<TValue> */
    private $produced;

    /** @var Held<TValue> */
    private $held;

    /**
     * @template TSetKey of array-key
     * @template TSetValue
     * @param Keyed<TSetKey> $keys
     * @param Produced<TSetValue> $produced
     * @param Held<TSetValue> $held
     */
    public function set(Keyed $keys, Produced $produced, Held $held): void
    {
        $this->keys = $keys;
        $this->produced = $produced;
        $this->held = $held;
    }

    /** @return array{Keyed<TKey>, Produced<TValue>, Held<TValue>} */
    public function all(): array
    {
        return [$this->keys, $this->produced, $this->held];
    }
}
