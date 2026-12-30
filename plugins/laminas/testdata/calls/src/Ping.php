<?php

namespace Shop;

use Psr\Http\Server\RequestHandlerInterface;

final class Ping implements RequestHandlerInterface
{
    public function handle($request)
    {
        return null;
    }
}
