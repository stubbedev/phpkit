<?php

namespace App\Returns;

final class Name
{
    #[\Override]
    public function __toString(): string
    {
        return 'name';
    }
}

/** @return iterable<int, string> */
function hidden(): iterable
{
    yield 'a';
    return 1;
}

/** @return \Generator<int, string, mixed, int> */
function visible(): \Generator
{
    yield 'a';
    return 1;
}

function &literal(): int
{
    return 5;
}

function &variable(int &$held): int
{
    return $held;
}

function text(): string
{
    return new Name();
}

function plain(string $text): string
{
    return $text;
}

/** @return non-empty-string */
function filled(): string
{
    return '';
}

function maybe(bool $flag): string
{
    if ($flag) {
        return 'yes';
    }
    return null;
}

function failing(bool $flag): string
{
    return $flag ? 'yes' : false;
}

function exact(): string
{
    return 'yes';
}

function converts(Name $name): string
{
    echo 'the ' . $name . (string) $name;
    return plain($name);
}
