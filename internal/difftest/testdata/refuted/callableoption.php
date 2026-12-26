<?php

use GuzzleHttp\Pool;
use GuzzleHttp\Psr7\Request;
use GuzzleHttp\Psr7\Response;
use GuzzleHttp\TransferStats;

$undefined = [];
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined[] = $message;

    return true;
});
$keyed = new ReflectionMethod(Pool::class, 'keyedRequestOptions');
$none = [
    [],
    ['allow_redirects' => []],
    ['allow_redirects' => true],
    ['allow_redirects' => ['on_redirect' => null], 'on_headers' => null, 'on_stats' => null, 'on_trailers' => null, 'progress' => null],
];
$kept = array_all($none, static fn (array $options): bool => $keyed->invoke(null, $options, 'key') === $options);

$called = [];
$note = static function (mixed ...$given) use (&$called): void {
    $called[] = end($given);
};
$options = $keyed->invoke(null, ['allow_redirects' => ['on_redirect' => $note], 'on_headers' => $note, 'on_stats' => $note, 'on_trailers' => $note, 'progress' => $note], 'key');
$request = new Request('GET', 'http://localhost/');
$response = new Response();
$options['allow_redirects']['on_redirect']($request, $response, $request->getUri());
$options['on_headers']($response, $request);
$options['on_stats'](new TransferStats($request));
$options['on_trailers']([], $response, $request);
$options['progress'](0, 0, 0, 0);
restore_error_handler();

return $undefined === [] && $kept && $called === array_fill(0, 5, 'key');
