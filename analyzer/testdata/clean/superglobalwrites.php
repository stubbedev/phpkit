<?php

declare(strict_types=1);

namespace SuperglobalWrites;

function writesGlobal(): void
{
    $GLOBALS['total'] = 1;
}

function writesSession(): void
{
    $_SESSION['total'] = 1;
}

function readsSession(): int
{
    return count($_SESSION);
}

function byFunction(): bool
{
    $GLOBALS['total'] = 0;
    writesGlobal();

    return $GLOBALS['total'] === 0;
}

function byClosure(): bool
{
    $f = static function (): void {
        $GLOBALS['total'] = 1;
    };
    $GLOBALS['total'] = 0;
    $f();

    return $GLOBALS['total'] === 0;
}

function byStatement(): bool
{
    $f = static function (): void {
        global $total;
        $total = 1;
    };
    $GLOBALS['total'] = 0;
    $f();

    return $GLOBALS['total'] === 0;
}

function inSession(): bool
{
    $_SESSION['total'] = 0;
    writesSession();

    return $_SESSION['total'] === 0;
}

function afterChecking(): bool
{
    $_SESSION['total'] = 0;
    if ($_SESSION['total'] !== 0) {
        return true;
    }
    writesSession();

    return $_SESSION['total'] === 0;
}

function atLeastIsset(): bool
{
    unset($_SESSION['total']);
    if (isset($_SESSION['total'])) {
        return true;
    }
    writesSession();

    return !isset($_SESSION['total']);
}

function keepsRead(): bool
{
    $_SESSION['total'] = 0;
    readsSession();

    return $_SESSION['total'] === 0;
}

function keepsUntouched(): bool
{
    $GLOBALS['total'] = 0;

    return $GLOBALS['total'] === 0;
}

function ordinary(): string
{
    if (!isset($_GET['page']) || !is_string($_GET['page'])) {
        return '';
    }
    $length = strlen($_GET['page']);

    return $length > 3 ? $_GET['page'] : trim($_GET['page']);
}

function method(): string
{
    $method = $_SERVER['REQUEST_METHOD'] ?? 'GET';
    foreach ($_COOKIE as $name => $value) {
        if ($name === 'method' && is_string($value)) {
            $method = $value;
        }
    }

    return is_string($method) ? $method : 'GET';
}
