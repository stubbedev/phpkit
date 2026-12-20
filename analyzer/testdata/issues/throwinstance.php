<?php

namespace App\ThrowInstance;

class Failure extends \Exception
{
}

class SpecificFailure extends Failure
{
}

function base(): void
{
    try {
        throw new \Exception('x');
    } catch (\RuntimeException $e) {
    }
}

function subclass(): void
{
    try {
        throw new Failure();
    } catch (SpecificFailure $e) {
    }
}

function parentCaught(): void
{
    try {
        throw new SpecificFailure();
    } catch (Failure $e) {
    }
}

function sibling(): void
{
    try {
        throw new \LogicException();
    } catch (\InvalidArgumentException $e) {
    }
}

function parameter(\Exception $e): void
{
    try {
        throw $e;
    } catch (\RuntimeException $caught) {
    }
}

function nested(): void
{
    try {
        try {
            throw new Failure();
        } catch (SpecificFailure $e) {
        }
    } catch (Failure $e) {
    }
}

function builtFirst(): void
{
    $e = new Failure();
    try {
        throw $e;
    } catch (SpecificFailure $caught) {
    }
}

function builtInside(): void
{
    try {
        $e = new Failure();
        throw $e;
    } catch (SpecificFailure $caught) {
    }
}

function eitherBuilt(bool $which): void
{
    $e = $which ? new Failure() : new \RuntimeException();
    try {
        throw $e;
    } catch (SpecificFailure $caught) {
    }
}

function cloned(): void
{
    $e = clone new Failure();
    try {
        throw $e;
    } catch (SpecificFailure $caught) {
    }
}
