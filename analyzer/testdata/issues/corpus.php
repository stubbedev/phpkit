<?php

namespace App\Corpus;

function unknownCaught(): string
{
    try {
        return 'ok';
    } catch (\Missing\ParseException $e) {
        return $e->getMessage();
    }
}

/** @phpstan-consistent-constructor */
class Lottery
{
    /** @param int<1, max>|null $outOf */
    public function __construct($outOf = null)
    {
    }

    /** @param int|null $outOf */
    public static function odds($outOf = null): static
    {
        return new static($outOf);
    }
}

/** @param \ReflectionClass<object> $class */
function attributeName(\ReflectionClass $class, string $attribute): ?string
{
    $instance = $class->getAttributes($attribute)[0]->newInstance();
    if (null !== $instance->name) {
        return $instance->name;
    }
    return null;
}

/**
 * @template TKey of array-key
 * @template TValue
 */
class Plucked
{
    /** @return static<array-key, mixed> */
    public function pluck()
    {
        return $this->copy();
    }

    /** @return static */
    public function copy()
    {
        return $this;
    }
}
