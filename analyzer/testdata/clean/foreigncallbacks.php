<?php

namespace ForeignCallbacks;

final class Text
{
    public function __construct(private \Closure $call)
    {
    }

    public function __toString(): string
    {
        ($this->call)();
        return 'a';
    }
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function handed(bool &$go, Text $text): void
{
    $go = true;
    echo implode('', array_map('strval', [$text]));
    show($go === true);
    $go = true;
    echo implode('', array_map(strval(...), [$text]));
    show($go === true);
    $go = true;
    echo call_user_func('strval', $text);
    show($go === true);
    $go = true;
    echo count(array_filter([$text], 'boolval'));
    show($go === true);
}

function called(bool &$go, Text $text): void
{
    $go = true;
    $byName = 'strval';
    echo $byName($text);
    show($go === true);
    $go = true;
    $byReference = strval(...);
    echo $byReference($text);
    show($go === true);
}

function counts(bool &$go, \Countable $all): void
{
    $go = true;
    echo implode('', array_map('count', [$all]));
    show($go === true);
}

function texts(bool &$go, \Stringable $text): void
{
    $go = true;
    echo implode('', array_map('strval', [$text]));
    show($go === true);
}
