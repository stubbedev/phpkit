<?php

namespace Checks\HiddenCallbacks;

use TypeError;

abstract class Base
{
    protected function short(string $word): bool
    {
        return strlen($word) < 4;
    }

    private function own(int $number): int
    {
        return $number + 1;
    }

    /**
     * @param list<int> $numbers
     * @return list<int>
     */
    public function raised(array $numbers): array
    {
        return array_map([$this, 'own'], $numbers);
    }
}

final class Words extends Base
{
    /**
     * @param list<string> $words
     * @return list<string>
     */
    public function kept(array $words): array
    {
        return array_values(array_filter($words, [$this, 'short']));
    }

    /**
     * @param list<string> $words
     * @return list<string>
     */
    public function loud(array $words): array
    {
        return array_map([self::class, 'upper'], $words);
    }

    /**
     * @param list<string> $words
     * @return list<string>
     */
    public function ordered(array $words): array
    {
        usort($words, [$this, 'compared']);

        return $words;
    }

    /** @param list<string> $words */
    public function joined(array $words): string
    {
        return array_reduce($words, [$this, 'append'], '');
    }

    /**
     * @param list<string> $words
     * @return list<list<string>>
     */
    public function filled(array $words): array
    {
        return array_values(array_filter([$words], [$this, 'holdsAny']));
    }

    /** @param list<string> $words */
    public function wrong(array $words): int
    {
        return count(array_filter($words, [$this, 'holdsAny']));
    }

    /** @param list<string> $words */
    public function wrongStatically(array $words): int
    {
        return count(array_map([self::class, 'negated'], $words));
    }

    private static function upper(string $word): string
    {
        return strtoupper($word);
    }

    private static function negated(\Countable $counted): int
    {
        return -count($counted);
    }

    private function compared(string $left, string $right): int
    {
        return $left <=> $right;
    }

    private function append(string $text, string $word): string
    {
        return $text . $word;
    }

    /** @param list<string> $words */
    private function holdsAny(array $words): bool
    {
        return $words !== [];
    }
}

$words = new Words();
$some = ['some', 'of', 'the', 'words'];
print(implode(',', [
    ...$words->kept($some),
    ...$words->loud($some),
    ...$words->ordered($some),
    $words->joined($some),
    count($words->filled($some)),
    ...$words->raised([1, 2]),
]));
foreach (['wrong', 'wrongStatically'] as $call) {
    try {
        $words->$call($some);
    } catch (TypeError) {
        print(' refused');
    }
}
