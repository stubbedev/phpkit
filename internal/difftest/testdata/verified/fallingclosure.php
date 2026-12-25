<?php

namespace Difftest\Verified;

/** @template TValue */
final class Unique
{
    /** @param list<TValue> $values */
    public function __construct(public array $values) {}

    /**
     * @param (callable(TValue): bool)|bool|TValue $test
     *
     * @return static
     */
    public function reject($test)
    {
        return new static(array_values(array_filter(
            $this->values,
            static fn ($value): bool => (is_callable($test) ? $test($value) : $test) !== true,
        )));
    }

    /** @return static */
    public function unique()
    {
        $exists = [];

        return $this->reject(function ($value) use (&$exists) {
            if (in_array($value, $exists, true)) {
                return true;
            }

            $exists[] = $value;
        });
    }
}

$given = [];
$recorded = static function (int $value) use (&$given) {
    if ($value > 1) {
        return true;
    }
};
foreach ([1, 2] as $value) {
    $given[] = $recorded($value);
}

return $given === [null, true] && (new Unique([1, 1, 2]))->unique()->values === [1, 2];
