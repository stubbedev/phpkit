<?php

$child = <<<'PHP'
require $argv[1];
defined('CURLOPT_SEEKFUNCTION') || define('CURLOPT_SEEKFUNCTION', 20167);

use GuzzleHttp\Handler\CurlFactory;
use GuzzleHttp\Handler\CurlMultiHandler;
use GuzzleHttp\Psr7\NoSeekStream;
use GuzzleHttp\Psr7\Request;
use GuzzleHttp\Psr7\Utils;

$factory = new CurlFactory(1);
$applied = static function (Closure $call): bool {
    try {
        $call();
    } catch (Throwable $error) {
        return str_ends_with($error->getMessage(), 'curl_setopt(): Argument #2 ($option) is not a valid cURL option');
    }

    return true;
};
$upload = new Request('PUT', 'http://localhost/', ['Content-Length' => '2000000'], new NoSeekStream(Utils::streamFor(str_repeat('a', 2000000))));
$held = [
    $applied(static fn () => (new ReflectionMethod($factory, 'clearEasyHandleCallbacks'))->invoke($factory, curl_init())),
    $applied(static fn () => (new ReflectionMethod(CurlMultiHandler::class, 'clearEasyHandleCallbacks'))->invoke(new CurlMultiHandler(), curl_init())),
    $applied(static fn () => $factory->create(new Request('HEAD', 'http://localhost/'), [])),
    $applied(static fn () => $factory->create($upload, [])),
];
echo json_encode(!in_array(false, $held, true));
PHP;

$autoload = dirname((new ReflectionClass(Composer\Autoload\ClassLoader::class))->getFileName(), 2) . '/autoload.php';
$process = proc_open([PHP_BINARY, '-r', $child, '--', $autoload], [1 => ['pipe', 'w']], $pipes);
$printed = stream_get_contents($pipes[1]);

return proc_close($process) === 0 && $printed === 'true';
