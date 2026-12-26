<?php

namespace MongoKeys;

use MongoDB\BSON\Document;
use MongoDB\BSON\Javascript;
use MongoDB\BSON\ObjectId;
use MongoDB\BSON\Serializable;
use MongoDB\Driver\BulkWrite;
use MongoDB\Driver\Command;
use MongoDB\Driver\Exception\InvalidArgumentException;
use MongoDB\Driver\Exception\UnexpectedValueException;
use MongoDB\Driver\Query;

use function MongoDB\Driver\Monitoring\mongoc_log;

function keyed(string $k): Query { return new Query([$k => 1]); }
function nested(string $k): Query { return new Query(['a' => ['b' => [$k => 1]]]); }
/** @param array<string, int> $filter */
function given(array $filter): Query { return new Query($filter); }
function anything(mixed $value): Query { return new Query(['a' => $value]); }
function held(\stdClass $value): Query { return new Query(['a' => $value]); }
function serialized(Serializable $value): Query { return new Query(['a' => $value]); }
/** @param array<string, int> $filter */
function command(array $filter): Command { return new Command($filter); }
/** @param array<string, int> $filter */
function document(array $filter): Document { return Document::fromPHP($filter); }
/** @param array<string, int> $filter */
function removed(BulkWrite $write, array $filter): void { $write->delete($filter); }
/** @param array<string, int> $values */
function updated(BulkWrite $write, ObjectId $id, array $values): void { $write->update(['_id' => $id], ['$set' => $values]); }
/** @param array<string, int> $scope */
function scoped(array $scope): Javascript { return new Javascript('a', $scope); }
/** @param array<string, int> $filter */
function writtenAfter(array $filter, string $k): Query { new Query($filter); $filter[$k] = 1; return new Query($filter); }
function level(int $level): void { mongoc_log($level, 'a', 'b'); }
function badLevel(): void { mongoc_log(7, 'a', 'b'); }

function literal(string $value, ObjectId $id): Query { return new Query(['a' => $value, 'b' => ['$in' => [$id, 1.5, null]]]); }
/** @param list<int> $ids */
function listed(array $ids): Query { return new Query(['a' => ['$in' => $ids]]); }
/** @param array{a: int, b?: string} $filter */
function shaped(array $filter): Query { return new Query($filter); }
function checkedKey(string $k): Query { return str_contains($k, "\0") ? new Query([]) : new Query([$k => 1]); }
function numbered(int $k): Query { return new Query(["field$k" => 1]); }
/** @param array<string, int> $sort */
function optioned(array $sort): Command { return new Command(['a' => 1], $sort); }
function built(string $value): Query { $filter = []; $filter['a'] = $value; $filter['b'] = 1; return new Query($filter); }
/** @param int<0, 6> $level */
function knownLevel(int $level): void { mongoc_log($level, 'a', 'b'); }
/** @param array<string, int> $filter
 * @throws UnexpectedValueException */
function declared(array $filter): Query { return new Query($filter); }
/** @throws InvalidArgumentException */
function declaredLevel(int $level): void { mongoc_log($level, 'a', 'b'); }
/** @param array<string, int> $filter */
function caught(array $filter): ?Query
{
    try {
        return new Query($filter);
    } catch (UnexpectedValueException) {
        return null;
    }
}
function needless(): ?Query
{
    try {
        return new Query(['a' => 1]);
    } catch (UnexpectedValueException) {
        return null;
    }
}
