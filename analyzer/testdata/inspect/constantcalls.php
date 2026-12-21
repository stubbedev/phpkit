<?php

namespace Inspect\ConstantCalls;

const LIMIT = 5;

class Options
{
    const NAME = 'name';
}

enum Suit: string
{
    case Hearts = 'h';
}

function reads(string $name, bool $first): void
{
    $extension = constant('CURLOPT_SHARE');
    $namespaced = constant('\Inspect\ConstantCalls\LIMIT');
    $member = constant('Inspect\ConstantCalls\Options::NAME');
    $case = constant('Inspect\ConstantCalls\Suit::Hearts');
    $class = constant('Inspect\ConstantCalls\Options::class');
    $either = constant($first ? 'PHP_OS' : 'M_PI');
    $missing = constant('NO_SUCH_CONSTANT');
    $missingMember = constant('Inspect\ConstantCalls\Options::OTHER');
    $unknown = constant($name);
}
