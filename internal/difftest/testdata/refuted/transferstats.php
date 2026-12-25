<?php

use GuzzleHttp\Handler\CurlFactory;
use GuzzleHttp\Handler\EasyHandle;
use GuzzleHttp\Psr7\Request;
use GuzzleHttp\TransferStats;

$create = new \ReflectionMethod(CurlFactory::class, 'createStats');
if (!$create->isPrivate() || (string) (new \ReflectionProperty(EasyHandle::class, 'handle'))->getType() !== '') {
    return false;
}

$executed = curl_init();
curl_setopt_array($executed, [CURLOPT_URL => 'nowhere:', CURLOPT_RETURNTRANSFER => true]);
curl_exec($executed);
$reset = curl_init('http://127.0.0.1:1/');
curl_reset($reset);

foreach ([curl_init(), $executed, $reset, curl_copy_handle($executed)] as $handle) {
    $stats = curl_getinfo($handle);
    if (!is_array($stats) || !array_all($stats, static fn(mixed $value, int|string $name): bool => is_string($name)) || !is_float($stats['total_time']) || !is_float(curl_getinfo($handle, CURLINFO_APPCONNECT_TIME))) {
        return false;
    }
    foreach ([null, new \RuntimeException()] as $failure) {
        $easy = new EasyHandle();
        $easy->handle = $handle;
        $easy->request = new Request('GET', 'http://a');
        $easy->createResponseException = $failure;
        $created = $create->invoke(null, $easy);
        if (!$created instanceof TransferStats || !is_float($created->getTransferTime()) || !is_float($created->getHandlerStat('appconnect_time'))) {
            return false;
        }
    }
}

return true;
