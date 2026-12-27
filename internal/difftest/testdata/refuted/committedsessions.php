<?php

$child = <<<'PHP'
use GuzzleHttp\Handler\StreamHandler;
use GuzzleHttp\Psr7\Request;

require $argv[1];

if (!class_exists('Openssl\Session', false)) {
    eval(<<<'SESSION'
        namespace Openssl;

        final class Session
        {
            public function isResumable(): bool { return true; }
            public function getProtocol(): string { return 'TLSv1.2'; }
            public function hasTicket(): bool { return true; }
            public function getTicketLifetimeHint(): int { return 3600; }
            public function getTimeout(): int { return 3600; }
            public function getCreatedAt(): int { return time(); }
        }
        SESSION);
}

$handlers = dirname((new ReflectionClass(StreamHandler::class))->getFileName());
$cache = file_get_contents($handlers . '/StreamTlsSessionCache.php');
eval(str_replace(['<?php', '\PHP_VERSION_ID >= 80600'], ['', 'true'], $cache, $replaced));

$handler = new StreamHandler(['transport_sharing' => 'handler_require']);
$stored = static function () use ($handler): array {
    $cache = (new ReflectionProperty($handler, 'sessionCache'))->getValue($handler);
    $sessions = (new ReflectionProperty($cache, 'sessions'))->getValue($cache);

    return array_column(array_merge(...array_values($sessions)), 'session');
};

$context = ['ssl' => ['verify_peer' => true]];
$apply = new ReflectionMethod($handler, 'applyTlsSessionResumption');
$commit = $apply->invokeArgs($handler, [new Request('GET', 'https://localhost/'), &$context]);
$receive = $context['ssl']['session_new_cb'];

$staged = new Openssl\Session();
$receive(null, $staged);
$before = $stored();
$commit();
$committed = $stored();
$late = new Openssl\Session();
$receive(null, $late);

echo json_encode($replaced === 2
    && $before === []
    && $committed === [$staged]
    && $stored() === [$staged, $late]);
PHP;

$autoload = dirname((new ReflectionClass(Composer\Autoload\ClassLoader::class))->getFileName(), 2) . '/autoload.php';
$process = proc_open([PHP_BINARY, '-r', $child, '--', $autoload], [1 => ['pipe', 'w']], $pipes);
$printed = stream_get_contents($pipes[1]);

return proc_close($process) === 0 && $printed === 'true';
