<?php

use Symfony\Component\HttpFoundation\HeaderUtils;
use Symfony\Component\HttpFoundation\Request;

$ports = [];
foreach (['host', 'host=a', 'host="a:80"', 'host=a:80', 'host="[::1]"', 'host="[::1]:81"', 'host=', 'host=;proto=https', 'for=b, host=a:82'] as $forwarded) {
    foreach (HeaderUtils::split($forwarded, ',;=') as $parts) {
        $host = HeaderUtils::combine($parts)['host'] ?? null;
        if ($host !== null && $host !== true && !is_string($host)) {
            return false;
        }
    }
    $request = Request::create('/', server: ['REMOTE_ADDR' => '10.0.0.1', 'HTTP_FORWARDED' => $forwarded]);
    Request::setTrustedProxies(['10.0.0.1'], Request::HEADER_FORWARDED);
    $ports[] = (int) $request->getPort();
}

return $ports === [80, 80, 80, 80, 80, 81, 80, 443, 82];
