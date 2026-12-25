<?php

use Illuminate\Http\Middleware\TrustProxies;
use Illuminate\Http\Request;

$middleware = new class extends TrustProxies {
    public function named(string $header): int
    {
        $this->headers = $header;

        return $this->getTrustedHeaderNames();
    }
};
$names = [
    'HEADER_X_FORWARDED_AWS_ELB', 'HEADER_FORWARDED', 'HEADER_X_FORWARDED_FOR', 'HEADER_X_FORWARDED_HOST',
    'HEADER_X_FORWARDED_PORT', 'HEADER_X_FORWARDED_PROTO', 'HEADER_X_FORWARDED_PREFIX',
];
foreach ($names as $name) {
    if ($middleware->named($name) !== constant(Request::class.'::'.$name)) {
        return false;
    }
}

return true;
