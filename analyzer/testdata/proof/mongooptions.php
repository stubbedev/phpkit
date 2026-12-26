<?php

namespace MongoOptions;

use MongoDB\Driver\BulkWrite;
use MongoDB\Driver\BulkWriteCommand;
use MongoDB\Driver\Command;
use MongoDB\Driver\Exception\UnexpectedValueException;
use MongoDB\Driver\Query;
use MongoDB\Driver\ReadPreference;

function collation(string $k): Query { return new Query([], ['collation' => [$k => 1]]); }
function comment(string $k): Query { return new Query([], ['comment' => [$k => 1]]); }
function hint(string $k): Query { return new Query([], ['hint' => [$k => 1]]); }
function let(string $k): Query { return new Query([], ['let' => [$k => 1]]); }
function max(string $k): Query { return new Query([], ['max' => [$k => 1]]); }
function min(string $k): Query { return new Query([], ['min' => [$k => 1]]); }
function projection(string $k): Query { return new Query([], ['projection' => [$k => 1]]); }
function sort(string $k): Query { return new Query([], ['sort' => [$k => 1]]); }
/** @param array<string, int> $by */
function given(array $by): Query { return new Query([], ['sort' => $by, 'limit' => 1]); }
/** @param array<string, mixed> $options */
function anyOption(array $options): Query { return new Query([], $options); }
/** @param array{sort?: array<string, int>, limit?: int} $options */
function shaped(array $options): Query { return new Query([], $options); }
function computed(string $option, string $k): Query { return new Query([], [$option => [$k => 1]]); }
function deeper(string $k): Query { return new Query([], ['projection' => ['a' => ['$slice' => [$k => 1]]]]); }
function asObject(string $k): Query { return new Query([], ['sort' => (object) [$k => 1]]); }
/** @param array<string, mixed> $options */
function spread(array $options): Query { return new Query([], ['limit' => 1, ...$options]); }
function opened(string $k): BulkWrite { return new BulkWrite(['let' => [$k => 1]]); }
function deleted(BulkWrite $write, string $k): void { $write->delete([], ['hint' => [$k => 1]]); }
function updated(BulkWrite $write, string $k): void { $write->update([], ['$set' => ['a' => 1]], ['arrayFilters' => [[$k => 1]]]); }
function command(string $k): BulkWriteCommand { return new BulkWriteCommand(['comment' => [$k => 1]]); }
function replacedOne(BulkWriteCommand $write, string $k): void { $write->replaceOne('a.b', [], ['a' => 1], ['sort' => [$k => 1]]); }
function tagged(string $k): ReadPreference { return new ReadPreference('secondary', [[$k => 'a']]); }
function hedged(string $k): ReadPreference { return new ReadPreference('secondary', null, ['hedge' => [$k => true]]); }

function literal(): Query { return new Query([], ['sort' => ['a' => -1], 'projection' => ['b' => 1], 'limit' => 5]); }
function valued(string $v): Query { return new Query([], ['comment' => $v, 'hint' => $v, 'let' => ['a' => $v]]); }
function otherOption(string $k): Query { return new Query([], ['modifiers' => [$k => 1], 'unknown' => [$k => 1]]); }
function optionKey(string $k, int $n): Query { return new Query([], [$k => $n]); }
/** @param array<string, int> $options */
function counted(array $options): Query { return new Query([], $options); }
/** @param array{sort?: array{a: int}, limit?: int} $options */
function limited(array $options): Query { return new Query([], $options); }
function checked(string $k): Query { return str_contains($k, "\0") ? new Query([]) : new Query([], ['sort' => [$k => 1]]); }
function commandOption(string $k): Command { return new Command(['ping' => 1], ['maxAwaitTimeMS' => 1, 'sort' => [$k => 1]]); }
function replacedFilters(BulkWriteCommand $write, string $k): void { $write->replaceOne('a.b', [], ['a' => 1], ['arrayFilters' => [[$k => 1]]]); }
function updatedMany(BulkWriteCommand $write, string $k): void { $write->updateMany('a.b', [], ['$set' => ['a' => 1]], ['sort' => [$k => 1]]); }
/** @param array<string, int> $options */
function keptOptions(array $options): Query { new Query([], $options); return new Query($options); }
function declared(string $k): Query
{
    try {
        return new Query([], ['sort' => [$k => 1]]);
    } catch (UnexpectedValueException) {
        return new Query([]);
    }
}
function needless(): Query
{
    try {
        return new Query([], ['sort' => ['a' => 1]]);
    } catch (UnexpectedValueException) {
        return new Query([]);
    }
}
