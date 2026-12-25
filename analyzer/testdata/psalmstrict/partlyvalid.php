<?php

declare(strict_types=1);

namespace Fixtures\PartlyValid;

final class Failure extends \RuntimeException
{
    public function __construct(\Throwable $previous)
    {
        parent::__construct($previous->getMessage(), $previous->getCode(), $previous);
    }
}

function rethrown(\Exception $previous): \LogicException
{
    return new \LogicException($previous->getMessage(), $previous->getCode(), $previous);
}

function typed(\TypeError $previous): \LogicException
{
    return new \LogicException($previous->getMessage(), $previous->getCode(), $previous);
}

function castCode(\PDOException $previous): \LogicException
{
    return new \LogicException($previous->getMessage(), (int) $previous->getCode(), $previous);
}

/** @return list<string> */
function names(mixed $text): array
{
    return explode('|', str_replace('%', '%%', $text));
}

/** @return list<string> */
function namesOfText(string $text): array
{
    return explode('|', str_replace('%', '%%', $text));
}

/** @return list<string> */
function namesOfChecked(mixed $text): array
{
    $replaced = str_replace('%', '%%', $text);

    return is_string($replaced) ? explode('|', $replaced) : [];
}

function pattern(mixed $text): string
{
    return '#' . preg_replace('/a/', '', $text) . '#';
}

function interfaceOf(string $class): string
{
    return key(class_implements($class)) ?? '';
}

function interfaceOfObject(object $of): string
{
    return key(class_implements($of)) ?? '';
}

function interfacesOf(string $class): int
{
    $count = 0;
    foreach (class_implements($class) as $interface) {
        ++$count;
    }

    return $count;
}

function lastPart(string $text): string
{
    $parts = preg_split('/a/', $text);

    return 'end: ' . end($parts);
}
