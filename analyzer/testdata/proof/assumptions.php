<?php

namespace App\Proof;

/**
 * @param list<int> $list
 * @param non-empty-list<int> $filled
 * @param array<string, int> $counts
 * @param array{id: int, name?: string} $row
 * @param int<0, 100> $percent
 */
function assumptions(array $list, array $filled, array $counts, array $row, int $n, int $percent, string $word): int
{
    $first = $list[0];
    $second = $filled[0];
    $third = $filled[1];
    $count = $counts[$word];
    $id = $row['id'];
    $letter = $word[0];
    $known = 'abc'[2];

    $sum = $n + 1;
    $safe = $percent + $percent;
    $product = $n * 2;
    $negated = -$n;
    $power = $percent ** 9;
    $small = $percent ** 9 % 7;
    $quotient = $n / -1;
    $n++;
    $percent--;

    $counts[$word] = 1;
    $made = [$word => 1, 'k' => 2, $n => 3];

    /** @var positive-int $claimed */
    $claimed = strlen($word);
    /** @var int $wider */
    $wider = strlen($word);

    return $first + $second;
}

/**
 * @param list<int> $list
 * @param array<string, int> $counts
 * @param array<string, list<string>> $groups
 */
function proven(array $list, array $counts, string $word, int $index, array $groups): int
{
    $total = 0;
    foreach ($counts as $key => $value) {
        $total = max($total, $counts[$key]);
    }
    if (isset($counts[$word])) {
        $total = $counts[$word];
    }
    if (array_key_exists($word, $counts)) {
        $total = $counts[$word];
    }
    if ($list !== []) {
        $total = $list[0];
    }
    for ($i = 0; $i < count($list); $i++) {
        $total = $list[$i];
    }
    if ($index >= 0 && $index < count($list)) {
        $total = $list[$index];
    }
    $total = $counts[$word] ?? $total;
    $groups['a'][] = 'b';
    $groups['b']['c'] ??= 'd';
    [$one, $two] = $list;
    foreach ($list as $at => $item) {
        $total = $list[$at];
    }
    unset($counts[$word]);
    while ($index > $total) {
        $index--;
        $index--;
    }
    if ($total < $index) {
        $total = $total + 1;
        $total = 1 + $total;
    }

    return $total;
}

final class Counter
{
    private int $seen = 0;

    /** @var int<0, 10> */
    private int $bounded = 0;

    public function count(): void
    {
        $this->seen++;
        $this->seen += 2;
        if ($this->bounded < 10) {
            $this->bounded++;
        }
        if ($this->seen < time()) {
            $this->seen++;
            $this->seen++;
        }
    }

    public function unknown($value)
    {
        /** @var self $other */
        $other = $value;

        return $other;
    }
}
