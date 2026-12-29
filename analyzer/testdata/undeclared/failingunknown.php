<?php

declare(strict_types=1);

namespace Undeclared\FailingUnknown;

final class Answer extends \Undeclared\Elsewhere\Response
{
}

final class Mixing
{
    use \Undeclared\Elsewhere\Codes;
}

final class Promising implements \Undeclared\Elsewhere\Promises
{
}

final class Page extends Known
{
}

class Known extends \Undeclared\Elsewhere\Response
{
}

final class Plain
{
}

function code($response) { return $response->getStatusCode(); }

function firstOf($list) { foreach ($list as $item) { return $item; } }

function size($list) { return count($list); }

echo code(new Answer());
echo code(new Mixing());
echo code(new Page());
echo size(new Answer());
echo size(new Promising());
echo code(new Plain());
echo size(new Plain());
