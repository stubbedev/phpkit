<?php

namespace MongoNullBytes;

use MongoDB\BSON\Javascript;
use MongoDB\BSON\Regex;
use MongoDB\Driver\Exception\InvalidArgumentException;

use function MongoDB\Driver\Monitoring\mongoc_log;

function pattern(string $s): Regex { return new Regex($s); }
function flags(string $s): Regex { return new Regex('a', $s); }
function script(string $s): Javascript { return new Javascript($s); }
function logged(string $s): void { mongoc_log(1, 'a', $s); }

function known(): Regex { return new Regex('a', 'i'); }
function knownScript(int $n): Javascript { return new Javascript("return $n"); }
function checked(string $s): ?Regex { return str_contains($s, "\0") ? null : new Regex($s); }

/** @throws InvalidArgumentException */
function declared(string $s): Regex { return new Regex($s); }

function caught(string $s): ?Regex
{
    try {
        return new Regex($s);
    } catch (InvalidArgumentException) {
        return null;
    }
}

function needless(): ?Regex
{
    try {
        return new Regex('a');
    } catch (InvalidArgumentException) {
        return null;
    }
}
