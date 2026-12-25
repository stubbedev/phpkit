<?php

namespace Difftest\Verified;

/**
 * @template TKey of array-key
 * @template TValue
 */
final class Sorted
{
    /** @param array<TKey, TValue> $values */
    public function __construct(public array $values) {}

    /** @param array<(callable(TValue, TValue): int)|(callable(TValue, TKey): int)> $comparisons */
    public function by(array $comparisons): void
    {
        uasort($this->values, function ($a, $b) use ($comparisons): int {
            foreach ($comparisons as $compare) {
                $result = $compare($a, $b);
                if ($result !== 0) {
                    return $result;
                }
            }

            return 0;
        });
    }
}

$refuses = static function (callable $sort): bool {
    try {
        $sort();
    } catch (\TypeError) {
        return true;
    }

    return false;
};
$byKey = static fn (string $value, int $key): int => $key;

return $refuses(static fn () => (new Sorted(['b', 'a']))->by([$byKey]))
    && $refuses(static fn () => (new \Illuminate\Support\Collection(['b', 'a']))->sortBy([$byKey]))
    && !$refuses(static fn () => (new \Illuminate\Support\Collection(['b', 'a']))->sortBy($byKey));
