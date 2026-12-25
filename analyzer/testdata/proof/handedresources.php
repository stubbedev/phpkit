<?php

namespace HandedResources;

/** @return resource */
function open()
{
    $h = fopen('php://memory', 'r+');
    if ($h === false) {
        throw new \RuntimeException();
    }
    return $h;
}

/** @param resource $h */
function shut($h): void
{
    fclose($h);
}

/** @param resource $h */
function shutThrough($h): void
{
    shut($h);
}

/** @param resource $h */
function write($h): void
{
    fwrite($h, 'x');
}

/** @param list<resource> $all */
function shutAll(array $all): void
{
    foreach ($all as $h) {
        fclose($h);
    }
}

/** @param resource $h */
function shutReference(&$h): void
{
    fclose($h);
}

function afterCall(): void
{
    $h = open();
    shut($h);
    fwrite($h, 'x');
}

function afterDeepCall(): void
{
    $h = open();
    shutThrough($h);
    write($h);
}

function closedPassed(): void
{
    $h = open();
    fclose($h);
    write($h);
}

function byClosure(): void
{
    $h = open();
    $f = function () use ($h): void {
        fclose($h);
    };
    $f();
    fwrite($h, 'x');
}

function byArrow(): void
{
    $h = open();
    $f = fn (): bool => fclose($h);
    $f();
    fwrite($h, 'x');
}

function inArray(): void
{
    $all = [open(), open()];
    foreach ($all as $h) {
        fclose($h);
    }
    fwrite($all[0], 'x');
}

function inArrayCalled(): void
{
    $all = [open(), open()];
    shutAll($all);
    fwrite($all[0], 'x');
}

function listed(): void
{
    $h = open();
    $all = [$h];
    shutAll($all);
    fwrite($h, 'x');
}

function appended(): void
{
    $h = open();
    $i = open();
    $all = [];
    $all[] = $h;
    $all[] = $i;
    foreach ($all as $each) {
        fclose($each);
    }
    fwrite($h, 'x');
}

function closedInArray(): void
{
    $h = open();
    $all = ['a' => $h];
    fclose($h);
    fwrite($all['a'], 'x');
}

function byReference(): void
{
    $h = open();
    shutReference($h);
    fwrite($h, 'x');
}

final class Stream
{
    /** @param resource $h */
    public function __construct(private $h) {}

    public function close(): void
    {
        fclose($this->h);
    }

    public function write(): void
    {
        fwrite($this->h, 'x');
    }
}

function method(): void
{
    $s = new Stream(open());
    $s->close();
    $s->write();
}

function given(): void
{
    $h = open();
    $s = new Stream($h);
    fclose($h);
    $s->write();
}

function builtinCalled(): void
{
    $h = open();
    call_user_func('HandedResources\shut', $h);
    fwrite($h, 'x');
}

function mappedClose(): void
{
    $h = open();
    array_map('fclose', [$h]);
    fwrite($h, 'x');
}

/** @return resource */
function returnsClosed()
{
    $h = open();
    fclose($h);
    return $h;
}

function gotClosed(): void
{
    fwrite(returnsClosed(), 'x');
}

function untyped($h): void
{
    fclose($h);
}

function afterUntyped(): void
{
    $h = open();
    untyped($h);
    fwrite($h, 'x');
}

// silent

function fine(): void
{
    $h = open();
    write($h);
    write($h);
    fclose($h);
    $h = open();
    write($h);
    if (is_resource($h)) {
        shut($h);
    }
}

function fineArray(): void
{
    $all = [open(), open()];
    foreach ($all as $h) {
        fwrite($h, 'x');
    }
    fwrite($all[0], 'x');
    foreach ($all as $h) {
        fwrite($h, 'x');
        fclose($h);
    }
}

final class Reset
{
    /** @var resource|null */
    private $h = null;

    public function close(): void
    {
        if ($this->h !== null) {
            fclose($this->h);
            $this->h = null;
        }
    }

    public function write(): void
    {
        $this->h ??= open();
        fwrite($this->h, 'x');
    }

    public function __destruct()
    {
        if ($this->h !== null) {
            fclose($this->h);
        }
    }
}

class Writer
{
    /** @param resource $h */
    public function put($h): void
    {
        fwrite($h, 'x');
    }

    /** @param resource $h */
    public function last($h): void
    {
        fclose($h);
    }
}

final class ClosingWriter extends Writer
{
    public function put($h): void
    {
        fwrite($h, 'x');
        fclose($h);
    }

    public function last($h): void
    {
        fwrite($h, 'x');
        fclose($h);
    }
}

function overridden(Writer $w): void
{
    $h = open();
    $w->put($h);
    $w->put($h);
}
