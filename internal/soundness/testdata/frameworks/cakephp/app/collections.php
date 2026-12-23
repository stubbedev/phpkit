<?php

namespace App;

use Cake\Collection\Collection;

/**
 * @param array<string, int> $numbers
 */
function collections(array $numbers): void
{
    $collection = new Collection($numbers);
    $mapped = $collection->map(fn (int $number): string => "n$number")->toArray();
    $named = $collection->map('strval')->toList();
    $filtered = $collection->filter(fn (int $number): bool => $number > 0)->toArray();
    $rejected = $collection->reject(fn (int $number): bool => $number > 0)->toArray();
    $unique = $collection->unique()->toArray();
    $extracted = $collection->extract('a')->toArray();
    $sorted = $collection->sortBy(fn (int $number): int => $number)->toArray();
    $grouped = $collection->groupBy(fn (int $number): int => $number)->toArray();
    $indexed = $collection->indexBy(fn (int $number): string => "k$number")->toArray();
    $counted = $collection->countBy(fn (int $number): string => "k$number")->toArray();
    $shuffled = $collection->shuffle()->toArray();
    $sampled = $collection->sample(1)->toArray();
    $taken = $collection->take(1)->toArray();
    $last = $collection->takeLast(1)->toArray();
    $skipped = $collection->skip(1)->toArray();
    $appended = $collection->append(['x', 1.5])->toArray();
    $prepended = $collection->prepend(['x'])->toArray();
    $item = $collection->appendItem('y')->toArray();
    $first = $collection->first();
    $end = $collection->last();
    $chunks = $collection->chunk(2)->toArray();
    $keyedChunks = $collection->chunkWithKeys(2)->toArray();
    $through = $collection->through(fn (Collection $all): array => [true])->toArray();
    $compiled = $collection->compile()->toArray();
    $compiledList = $collection->compile(false)->toArray();
    $buffered = $collection->buffered()->toArray();
    $lazy = $collection->lazy()->toArray();
    $stopped = $collection->stopWhen(fn (int $number): bool => $number > 3)->toArray();
    $zipped = $collection->zip([1, 2])->toArray();
    $list = $collection->toList();
    $unkeyed = $collection->toArray(false);
    $sum = $collection->sumOf();
    $max = $collection->max(fn (int $number): int => $number);
    $average = $collection->avg();
    $empty = $collection->isEmpty();
    $count = $collection->count();
}

function inserts(): void
{
    $rows = new Collection([['a' => 1], ['a' => 2]]);
    $inserted = $rows->insert('b', [1, 2])->toArray();
    $combined = $rows->combine('a', 'a')->toArray();
    $matched = $rows->match(['a' => 1])->toArray();
    $firstMatch = $rows->firstMatch(['a' => 2]);
    $transposed = $rows->transpose()->toArray();
}
