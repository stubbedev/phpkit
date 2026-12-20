<?php

namespace App\Exceptions;

class Missing extends \RuntimeException
{
}

class Denied extends \RuntimeException
{
}

class Invalid extends \LogicException
{
    public function __construct(string $message)
    {
        parent::__construct($message);
    }
}

class Plain
{
}

/** @throws Missing */
function find(): string
{
    throw new Missing('missing');
}

function unknown(): string
{
    return 'text';
}

/** @throws void */
function safe(): string
{
    return 'text';
}

function nothing(): string
{
    try {
        $value = 'text';
    } catch (\RuntimeException $e) {
        $value = $e->getMessage();
    }
    return $value;
}

function thrownOther(): void
{
    try {
        throw new Missing('missing');
    } catch (Denied $e) {
    } catch (Missing $e) {
    }
}

function declaredOther(): string
{
    try {
        return find();
    } catch (Denied | Missing $e) {
        return $e->getMessage();
    } catch (\Exception $e) {
        return $e->getMessage();
    }
}

function caughtBefore(): void
{
    try {
        throw new Missing('missing');
    } catch (Missing $e) {
    } catch (\Throwable $e) {
    }
}

function declaredCaughtBefore(): string
{
    try {
        return find();
    } catch (Missing $e) {
        return 'missing';
    } catch (\Throwable $e) {
        return 'other';
    }
}

function voidDeclared(): string
{
    try {
        return safe();
    } catch (\Exception $e) {
        return 'never';
    }
}

function implicitCalls(\Stringable $text, \DirectoryIterator $values, \Closure $callback, string ...$items): string
{
    try {
        return unknown();
    } catch (Denied $e) {
    }
    try {
        return strtoupper('text');
    } catch (Denied $e) {
    }
    try {
        return $callback();
    } catch (Denied $e) {
    }
    try {
        return 'text' . $text;
    } catch (Denied $e) {
    }
    try {
        foreach ($values as $item) {
        }
    } catch (Denied $e) {
    }
    try {
        foreach ($items as $item) {
        }
        throw new Invalid('invalid');
    } catch (Denied $e) {
    } catch (Invalid $e) {
    }
    return 'text';
}

function nested(): void
{
    try {
        try {
            throw new Denied('denied');
        } catch (Denied $e) {
        }
    } catch (Denied $e) {
    }
}

/**
 * @throws Missing
 * @throws Denied
 */
function partlyThrown(): string
{
    return find();
}

/** @throws Missing|Denied */
function implicitlyThrown(): string
{
    return unknown();
}

/** @throws \Exception|\RuntimeException */
function absorbed(): void
{
    throw new Invalid('invalid');
}

/** @throws string */
function notThrowable(): void
{
}

/** @throws Plain|Missing */
function partlyNotThrowable(): string
{
    return find();
}

/** @throws \Missing\Unknown */
function unknownThrown(): string
{
    return unknown();
}

final class Repository
{
    /** @throws Denied */
    public function load(): string
    {
        return find();
    }
}

class OpenRepository
{
    /** @throws Denied */
    public function load(): string
    {
        return find();
    }

    /** @throws Denied */
    private function fetch(): string
    {
        return find();
    }

    public function fetched(): string
    {
        return $this->fetch();
    }
}

class Runner
{
    /**
     * @param-immediately-invoked-callable $callback
     * @throws void
     */
    public function now(callable $callback): void
    {
    }

    /**
     * @param-later-invoked-callable $callback
     * @throws void
     */
    public function later(callable $callback): void
    {
    }
}

/**
 * @param-later-invoked-callable $callback
 * @throws void
 */
function defer(callable $callback): void
{
}

function invokedVariable(Runner $runner): void
{
    $callback = function (): void {
        throw new Denied('denied');
    };
    try {
        $runner->now($callback);
    } catch (Denied $e) {
    }
}

function laterLiteral(Runner $runner): void
{
    try {
        $runner->later(function (): void {
            throw new Denied('denied');
        });
    } catch (Denied $e) {
    }
    try {
        defer(function (): void {
            throw new Denied('denied');
        });
    } catch (Denied $e) {
    }
}
