<?php

namespace App\ClosedResources;

/** @param resource $h */
function written($h): void
{
    fclose($h);
    fwrite($h, 'x');
}

/** @param resource $h */
function perhaps($h, bool $done): void
{
    if ($done) {
        fclose($h);
    }
    fwrite($h, 'x');
}

/** @param resource $h */
function finished($h): void
{
    try {
        fwrite($h, 'x');
    } finally {
        fclose($h);
    }
    rewind($h);
}

/**
 * @param resource $h
 * @return resource
 */
function recovered($h, bool $strict)
{
    try {
        store($h);
    } catch (\RuntimeException) {
        if ($strict) {
            fclose($h);
        }
        echo 'failed';
    }
    rewind($h);

    return $h;
}

/** @param resource $h */
function store($h): void
{
    if (fwrite($h, 'x') === false) {
        throw new \RuntimeException();
    }
}

/** @param resource $h */
function repeated($h, int $times): void
{
    for ($i = 0; $i < $times; $i++) {
        fclose($h);
    }
}

/** @param resource $h */
function shared($h): void
{
    $same = $h;
    fclose($h);
    store($same);
}

/** @param resource $h */
function listed($h): void
{
    closedir($h);
    readdir($h);
}

final class Lock
{
    /** @param resource $handle */
    public function __construct(private $handle)
    {
    }

    public function close(): bool
    {
        return fclose($this->handle);
    }

    public function reused(): void
    {
        fclose($this->handle);
        fwrite($this->handle, 'x');
    }
}

final class Slot
{
    /** @var resource|closed-resource */
    public $handle;

    /** @param resource $handle */
    public function __construct($handle)
    {
        $this->handle = $handle;
    }

    public function close(): void
    {
        fclose($this->handle);
        echo get_resource_type($this->handle), get_resource_id($this->handle), gettype($this->handle);
    }
}

/** @param resource $h */
function asked($h, bool $done): void
{
    if ($done) {
        fclose($h);
    }
    if (is_resource($h)) {
        fwrite($h, 'x');
    }
}

/** @param resource $h */
function reopened($h): void
{
    fclose($h);
    $h = fopen('php://memory', 'r');
    if ($h !== false) {
        rewind($h);
    }
}

/** @param resource $h */
function left($h, bool $done): void
{
    if ($done) {
        fclose($h);

        return;
    }
    rewind($h);
}

/** @param list<resource> $all */
function each(array $all): void
{
    foreach ($all as $h) {
        rewind($h);
        fclose($h);
    }
}

/** @param resource $h */
function renewed($h): void
{
    $renew = function () use (&$h): void {
        $h = tmpfile() ?: throw new \RuntimeException();
    };
    fclose($h);
    $renew();
    rewind($h);
}
