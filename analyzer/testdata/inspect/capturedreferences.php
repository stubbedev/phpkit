<?php

namespace Inspect\CapturedReferences;

final class Job
{
    /** @param callable(): void $body */
    public function __construct(callable $body)
    {
    }

    /**
     * @param callable(): void $body
     * @return list<string>
     */
    public static function run(callable $body): array
    {
        return [];
    }
}

function captures(): void
{
    $previous = null;
    $previous = set_error_handler(static function (int $level, string $message) use (&$previous): bool {
        $handler = $previous;

        return $handler !== null && $handler($level, $message) !== false;
    });
    $job = new Job(function () use (&$job): void {
        $itself = $job;
    });
    $lines = Job::run(function () use (&$lines): void {
        $earlier = $lines;
    });
    $kept = array_filter([1], function (int $n) use (&$kept): bool {
        $before = $kept;

        return $n > 0;
    });
    $fresh = [function () use (&$fresh, &$other): void {
        $unset = $fresh;
        $created = $other;
        $other = 'x';
    }];
    $recursive = function (int $n) use (&$recursive): int {
        $again = $recursive;

        return $n;
    };
}
