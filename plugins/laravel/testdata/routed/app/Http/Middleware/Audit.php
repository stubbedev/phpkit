<?php

namespace Store\Http\Middleware;

class Audit
{
    public function handle(mixed $request, \Closure $next): mixed
    {
        return $next($request);
    }
}
