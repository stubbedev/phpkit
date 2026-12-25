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

final class WriteOnly
{
    public function __set(string $name, int $value): void
    {
    }

    public function matched(string $text, int $flags): mixed
    {
        $match = $flags > 0 ? 'preg_match_all' : 'preg_match';
        $match('/\w+/', $text, $matches, $flags | PREG_UNMATCHED_AS_NULL);

        return $matches;
    }
}

/**
 * @param list<float> $floats
 * @param array{int, int} $pair
 * @param array{0: int, 1?: int} $optional
 */
function keyed(WriteOnly $written, array $floats, array $pair, array $optional, float $float): void
{
    $written->absent = 1;
    echo $written->absent;
    array_fill_keys($floats, 0);
    array_fill_keys([$float], 0);
    array_fill_keys([1.5, 'a', true], 0);
    array_combine($floats, $floats);
    array_combine(['a', 'b'], $pair);
    array_combine(['a', 'b'], $optional);
    implode(',', $floats);
    implode(',', [1.5]);
}

function refused(\Closure $closure, \Swoole\Async\Client $asynchronous, \Swoole\Coroutine\Http\Client $http, string $locale): void
{
    $closure->getCurrent();
    \Closure::getCurrent();
    $asynchronous->getSocket();
    $http->setData('a', 3);
    call_user_func_array('strlen', []);
    call_user_func_array('strlen', ['a']);
    call_user_func_array(strlen(...), [1, 2]);
    numfmt_create('da_DK', \NumberFormatter::DECIMAL);
    numfmt_create($locale, \NumberFormatter::DECIMAL);
    \NumberFormatter::create('%s', \NumberFormatter::DECIMAL);
    new \NumberFormatter('sr-Latn-RS', \NumberFormatter::DECIMAL);
    socket_addrinfo_lookup('localhost', null, ['ai_family' => AF_INET]);
    socket_addrinfo_lookup('localhost', null, ['family' => AF_INET]);
}

function children(\RecursiveArrayIterator $array, \RecursiveIteratorIterator $nested, \SimpleXMLElement $xml): void
{
    $array->getChildren();
    $nested->callGetChildren();
    $xml->current();
    $xml->key();
}

function relay(): void
{
    new \Relay\Cluster\FullscanGenerator();
    \Relay\Table::keys(['a']);
    \Relay\Table::keys([]);
    \Relay\Table::recordMetrics('k', 3, 4, ['+a' => 1]);
    \Relay\Table::recordMetrics('k', 2, 4, ['a' => 1]);
    \Relay\Table::recordMetrics('k', 2, 4, ['+a' => 1, '~b' => 2.5]);
    \Couchbase\Extension\createTransactions();
}
