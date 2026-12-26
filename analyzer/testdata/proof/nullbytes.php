<?php

declare(strict_types=1);

namespace Proof\NullBytes;

function plain(string $path): void
{
    touch($path);
}

function written(): void
{
    touch('/tmp/a');
    touch(__DIR__ . '/a');
    touch(__FILE__);
    touch("/tmp/a\0b");
}

function writtenIn(int $number): void
{
    touch("/tmp/$number/\0");
}

/** @param non-empty-string $path */
function thrownAsTypeError(string $path): string
{
    return (string) mime_content_type($path);
}

/** @param numeric-string $digits */
function kinds(string $digits, int $number, bool $flag): void
{
    touch($digits);
    touch(Holder::class);
    touch('/tmp/' . $number);
    touch('/tmp/' . ($number % 7) . (int) $flag . (string) $number);
    touch("/tmp/{$number}/" . ($flag ? 'a' : 'b'));
}

function nameOfAnonymousClass(object $of): void
{
    touch($of::class);
}

function partInAnotherEncoding(): void
{
    touch(mb_substr('abc', 1, null, 'UTF-16'));
}

function refusedBefore(string $path): void
{
    touch($path);
    unlink($path);
    chmod($path . '/a', 0600);
}

function guarded(string $file, string $directory, string $path): void
{
    if (is_file($file)) {
        unlink($file);
    }
    if (!is_dir($directory)) {
        rmdir($directory);
    }
    if (str_contains($path, "\0")) {
        return;
    }
    unlink($path);
}

function guardedElsewhere(bool $flag, string $path): void
{
    if ($flag && !is_file($path)) {
        return;
    }
    unlink($path);
}

function otherNeedle(string $path): void
{
    if (str_contains($path, 'a')) {
        return;
    }
    unlink($path);
}

function results(): void
{
    $path = tempnam(sys_get_temp_dir(), 'x');
    if ($path !== false) {
        unlink($path);
    }
    touch(dirname(__DIR__) . '/a');
}

function resultsOf(string $path): void
{
    touch(dirname($path));
}

function resultsOfOthers(): void
{
    touch((string) file_get_contents('/tmp/a'));
}

function decoded(): void
{
    touch(urldecode('a%00b'));
}

function givenAnother(string $path, string $other): void
{
    if (is_file($path)) {
        $path = $other;
        unlink($path);
    }
}

function appended(string $path, string $other): void
{
    if (is_dir($path)) {
        $path .= $other;
        rmdir($path);
    }
}

/** @param list<string> $all */
function spreads(array $all): void
{
    echo strtoupper(...$all);
    unlink(...$all);
}

function changed(string &$path): void
{
    $path .= "\0";
}

function changedByReference(string $path): void
{
    if (is_dir($path)) {
        changed($path);
        rmdir($path);
    }
}

/** @param list<string> $paths */
function eachOne(string $path, array $paths): void
{
    if (!is_dir($path)) {
        return;
    }
    foreach ($paths as $path) {
        rmdir($path);
    }
}

function inLoop(string $path, string $other, int $times): void
{
    if (!is_dir($path)) {
        return;
    }
    for ($i = 0; $i < $times; $i++) {
        touch($path);
        $path = $other;
    }
}

final class Holder
{
    public function __construct(private string $path) {}

    public function replace(string $path): void
    {
        $this->path = $path;
    }

    public function kept(): void
    {
        if (is_dir($this->path)) {
            rmdir($this->path);
        }
    }

    public function replaced(string $path): void
    {
        if (is_dir($this->path)) {
            $this->replace($path);
            rmdir($this->path);
        }
    }
}

function triedAgain(string $path): void
{
    try {
        touch($path);
    } catch (\ValueError) {
        touch($path);
    }
}

function afterTrying(string $path): void
{
    try {
        touch($path);
    } catch (\ValueError) {
        echo 'refused';
    }
    unlink($path);
}

function leftByTrying(string $path): void
{
    try {
        touch($path);
    } catch (\ValueError) {
        return;
    }
    unlink($path);
}

function watched(\EvLoop $loop, string $path): void
{
    $loop->stat($path, 0.0, static fn (): null => null);
}

function sent(\Swoole\Coroutine\Http\Client $client, string $path): void
{
    $client->addFile('/tmp/a', $path);
    $client->download($path, '/tmp/a');
    $client->addFile($path, 'a');
}
