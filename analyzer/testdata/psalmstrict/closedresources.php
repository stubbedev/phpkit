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

final class Pool
{
    public int $current = 0;

    /** @var array<int, resource|closed-resource> */
    private array $handles = [];

    /** @param resource $h */
    public function add(int $key, $h): void
    {
        $this->handles[$key] = $h;
    }

    public function same(int $key): void
    {
        if (is_resource($this->handles[$key])) {
            fclose($this->handles[$key]);
            store($this->handles[$key]);
        }
    }
}

/** @param array<int, resource> $all */
function sameKey(array $all, int $key): void
{
    fclose($all[$key]);
    rewind($all[$key]);
}

/** @param array<int, resource> $all */
function samePropertyKey(array $all, Pool $pool): void
{
    fclose($all[$pool->current]);
    rewind($all[$pool->current]);
}

/** @param array<int, resource> $all */
function otherKey(array $all, int $key, int $other): void
{
    fclose($all[$key]);
    rewind($all[$other]);
}

/** @param array<int, resource> $all */
function movedKey(array $all, int $key): void
{
    fclose($all[$key]);
    $key++;
    rewind($all[$key]);
}

/** @param array<int, resource> $all */
function movedPropertyKey(array $all, Pool $pool): void
{
    fclose($all[$pool->current]);
    $pool->current = 4;
    rewind($all[$pool->current]);
}

/** @param array<int, resource> $all */
function sharedKey(array $all, int $key): void
{
    $shared = &$key;
    fclose($all[$key]);
    $shared = 4;
    rewind($all[$key]);
}

/** @param array<int, resource> $all */
function capturedKey(array $all, int $key): void
{
    $move = function () use (&$key): void {
        $key = 4;
    };
    fclose($all[$key]);
    $move();
    rewind($all[$key]);
}

/**
 * @param array<int, resource> $all
 * @param array<int, resource> $rest
 */
function capturedHolder(array $all, array $rest, int $key): void
{
    $renew = function () use (&$all, $rest): void {
        $all = $rest;
    };
    fclose($all[$key]);
    array_map($renew, [1]);
    rewind($all[$key]);
}

/**
 * @param array<int, resource> $all
 * @param resource $h
 */
function refilled(array $all, int $key, $h): void
{
    fclose($all[$key]);
    $all[$key] = $h;
    rewind($all[$key]);
}

/** @param array<int, resource> $all */
function eachKey(array $all): void
{
    foreach (array_keys($all) as $key) {
        rewind($all[$key]);
        fclose($all[$key]);
    }
}

/** @param \ArrayAccess<int, resource> $opened */
function openedOnRead(\ArrayAccess $opened, int $key): void
{
    if (isset($opened[$key])) {
        fclose($opened[$key]);
        rewind($opened[$key]);
    }
}

function moveCurrent(): void
{
    $GLOBALS['current'] = 4;
}

/** @param array<int, resource> $all */
function globalKey(array $all): void
{
    /** @var int $current */
    global $current;
    fclose($all[$current]);
    moveCurrent();
    rewind($all[$current]);
}

/** @param array<int, resource> $all */
function globalKeyKept(array $all): void
{
    /** @var int $current */
    global $current;
    fclose($all[$current]);
    echo strlen('closed');
    rewind($all[$current]);
}

function openShared(): void
{
    $GLOBALS['opened'] = STDIN;
}

function globalHandle(): void
{
    /** @var resource $opened */
    global $opened;
    fclose($opened);
    openShared();
    rewind($opened);
}

final class Several
{
    /** @var array<int, resource> */
    private array $handles = [];

    /** @var array<string, array<int, resource|closed-resource>> */
    private array $nested = [];

    /** @var array<int, resource|closed-resource> */
    private array $either = [];

    /** @param resource $h */
    public function add(int $key, $h): void
    {
        $this->handles[$key] = $h;
        $this->either[$key] = $h;
        $this->nested['a'][$key] = $h;
    }

    public function closed(int $key): void
    {
        fclose($this->handles[$key]);
    }

    public function closedDeep(int $key): void
    {
        if (is_resource($this->nested['a'][$key])) {
            fclose($this->nested['a'][$key]);
        }
    }

    public function closedBefore(int $key, bool $done): void
    {
        if (!is_resource($this->either[$key])) {
            return;
        }
        if ($done) {
            fclose($this->either[$key]);
        }
        rewind($this->either[$key]);
    }

    public function closedAndLeft(int $key, bool $done): void
    {
        if (!is_resource($this->either[$key])) {
            return;
        }
        if ($done) {
            fclose($this->either[$key]);

            return;
        }
        rewind($this->either[$key]);
    }

    /** @param resource $h */
    public function closedAndReplaced(int $key, bool $done, $h): void
    {
        if (!is_resource($this->either[$key])) {
            return;
        }
        if ($done) {
            fclose($this->either[$key]);
            $this->either[$key] = $h;
        }
        rewind($this->either[$key]);
    }

    public function closedAndAsked(int $key, bool $done): void
    {
        if ($done && is_resource($this->either[$key])) {
            fclose($this->either[$key]);
        }
        if (is_resource($this->either[$key])) {
            rewind($this->either[$key]);
        }
    }

    public function closedAll(): void
    {
        foreach ($this->either as $key => $h) {
            if (is_resource($h)) {
                fclose($h);
            }
            unset($this->either[$key]);
        }
    }
}

/** @param array<int, resource> $all */
function closedInRound(array $all, int $key, int $rounds): void
{
    for ($i = 0; $i < $rounds; $i++) {
        rewind($all[$key]);
        fclose($all[$key]);
    }
}

/** @param array<int, resource> $all */
function closedInBranch(array $all, int $key, bool $done): void
{
    if ($done) {
        fclose($all[$key]);
    }
    rewind($all[$key]);
}

final class Kept
{
    /** @var resource|closed-resource|null */
    private $handle = null;

    public function open(): void
    {
        $this->handle = tmpfile() ?: null;
    }

    public function closedOrOpened(bool $done): void
    {
        if (!is_resource($this->handle)) {
            return;
        }
        if ($done) {
            fclose($this->handle);
        } else {
            $this->forget();
        }
        echo $this->handle === null ? 'none' : 'some';
    }

    public function openedAgain(bool $done): void
    {
        if (!is_resource($this->handle)) {
            return;
        }
        if ($done) {
            fclose($this->handle);
            $this->open();
        }
        echo $this->handle === null ? 'none' : 'some';
    }

    private function forget(): void
    {
        $this->handle = null;
    }
}

final class Reopening
{
    /** @var resource */
    private $handle;

    /** @param resource $handle */
    public function __construct($handle)
    {
        $this->handle = $handle;
    }

    public function open(): void
    {
        $this->handle = tmpfile() ?: throw new \RuntimeException();
    }

    public function openedAgain(bool $done): void
    {
        if ($done) {
            fclose($this->handle);
            $this->open();
        }
        rewind($this->handle);
    }

    public function closed(bool $done): void
    {
        if ($done) {
            fclose($this->handle);
        }
        rewind($this->handle);
    }

    public function closedInRound(int $times): void
    {
        for ($i = 0; $i < $times; $i++) {
            fclose($this->handle);
        }
    }
}
