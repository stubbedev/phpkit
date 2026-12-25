<?php

$middleware = new class extends \Illuminate\Http\Middleware\TrustProxies {
    protected $headers = 'HEADER_X_FORWARDED_FOR';

    public function names(): int
    {
        return $this->getTrustedHeaderNames();
    }
};

return $middleware->names() === \Illuminate\Http\Request::HEADER_X_FORWARDED_FOR;
