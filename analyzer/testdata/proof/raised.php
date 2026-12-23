<?php

namespace Raised;

/** @param non-empty-string $path */
function opened(string $path, string $any): void
{
    fopen($path, 'r');
    fopen($any, 'r');
    try {
        fopen($any, 'r');
    } catch (\ValueError) {
    }
}

function divided(int $by): \GMP
{
    if ($by !== 0) {
        return gmp_div(1, $by);
    }

    return gmp_div(1, $by);
}

/** @param resource $directory */
function listed($directory): string|false
{
    readdir();

    return readdir($directory);
}

function named(string $name): void
{
    define('Raised\ANSWER', 42);
    define('M_PI', 3);
    define($name, 1);
}

/**
 * @param array<string, int> $named
 * @param list<int> $listed
 */
function passed(array $named, array $listed): void
{
    call_user_func_array(max(...), $named);
    call_user_func_array(max(...), $listed);
}

function warned(string $packed): mixed
{
    return igbinary_unserialize($packed);
}

/** @param resource $stream */
function separated($stream, \SplFileObject $file, \SplTempFileObject $temporary, string $separator): void
{
    fputcsv($stream, ['a'], ';', '"', '');
    fputcsv($stream, ['a'], ';;', '"', '');
    fgetcsv($stream, null, $separator, '"', '');
    str_getcsv('a', ';', '', '');
    $file->setCsvControl("\t", '"', '\\');
    $file->setCsvControl(escape: '\\\\');
    $temporary->fputcsv(['a'], ';;', '"', '');
}

function matched(string $text, int $flags): void
{
    preg_match('/a/', $text, $matches, PREG_OFFSET_CAPTURE | PREG_UNMATCHED_AS_NULL);
    preg_match('/a/', $text, $matches, PREG_SET_ORDER);
    preg_match('/a/', $text, $matches, $flags);
    preg_match_all('/a/', $text, $matches, PREG_SET_ORDER | PREG_OFFSET_CAPTURE);
    preg_match_all('/a/', $text, $matches, PREG_SET_ORDER | PREG_PATTERN_ORDER);
}

function rescheduled(\EvLoop $loop, \ZMQContext $context): void
{
    new \EvPeriodic(1.0, 0.0, strlen(...), static fn (): int => 1);
    new \EvPeriodic(1.0, 0.0, static fn (\EvPeriodic $watcher, float $now): float => $now + 1.0, static fn (): int => 1);
    $loop->periodic(1.0, 0.0, null, static fn (): int => 1);
    $context->getSocket(\ZMQ::SOCKET_REQ, null, strlen(...));
}
