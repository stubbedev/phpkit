<?php

use Illuminate\Http\Middleware\TrustProxies;
use Illuminate\Http\Request;

$trust = new class extends TrustProxies {
    public function given(Request $request, array $addresses): void
    {
        $this->setTrustedProxyIpAddressesToSpecificIps($request, $addresses);
    }
};
$request = Request::create('/', 'GET', [], [], [], ['REMOTE_ADDR' => '10.0.0.1']);
foreach ([[], ['10.0.0.2'], ['a' => 'REMOTE_ADDR', 5 => '10.0.0.3'], [null, 7, ['nested']]] as $addresses) {
    $trust->given($request, $addresses);
    $proxies = Request::getTrustedProxies();
    if (!array_is_list($proxies) || count($proxies) !== count($addresses)) {
        return false;
    }
}

return true;
