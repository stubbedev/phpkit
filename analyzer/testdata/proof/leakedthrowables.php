<?php
namespace LeakedThrowables;

function rethrows(\Throwable $e): void { throw $e; }
function usesRethrows(): void { rethrows(new \RuntimeException()); }

final class Held
{
    public ?\Throwable $failure = null;

    public function check(): void
    {
        if ($this->failure) {
            throw $this->failure;
        }
    }
}
function usesHeld(Held $held): void { $held->check(); }

/** @throws \Throwable */
function tagged(): void { throw new \RuntimeException(); }
function callsTagged(): void { tagged(); }
function usesTagged(): void { callsTagged(); }

function withoutErrors(\Throwable $e): void
{
    try {
        throw $e;
    } catch (\Error) {
    }
}
function usesWithoutErrors(): void { withoutErrors(new \RuntimeException()); }

function withoutExceptions(\Throwable $e): void
{
    try {
        throw $e;
    } catch (\Exception) {
    }
}
function usesWithoutExceptions(): void { withoutExceptions(new \RuntimeException()); }

function cleansUp(): void
{
    try {
        echo 1;
    } catch (\Throwable $e) {
        echo 2;
        throw $e;
    }
}
function usesCleansUp(): void { cleansUp(); }

function exception(\Exception $e): void { throw $e; }
function usesException(): void { exception(new \RuntimeException()); }
