<?php

use Illuminate\Filesystem\Filesystem;
use Symfony\Component\Console\Application;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Terminal;
use Symfony\Component\Console\Tester\ApplicationTester;
use Symfony\Component\Console\Tester\CommandTester;
use Symfony\Component\HttpFoundation\Request;

$refusing = new class {
    public $context;

    public function stream_open($path, $mode, $options, &$opened): bool
    {
        return true;
    }

    public function stream_read(int $count): string|false
    {
        return false;
    }

    public function stream_eof(): bool
    {
        return true;
    }

    public function stream_stat(): array|false
    {
        return false;
    }
};
stream_wrapper_register('refusing', $refusing::class);
$sockets = stream_socket_pair(PHP_OS_FAMILY === 'Windows' ? STREAM_PF_INET : STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
stream_set_blocking($sockets[0], false);
$streams = array_filter([
    fopen('php://memory', 'w'), fopen('php://temp', 'r+'), fopen('php://output', 'w'), fopen('data:,text', 'r'), fopen('refusing://a', 'r'),
    $sockets[0], popen('exit', 'r'), @fopen('/dev/null', 'w'), @fopen('/', 'r'),
]);
foreach ($streams as $stream) {
    if (!is_string(@stream_get_contents($stream))) {
        return false;
    }
}

$file = tempnam(sys_get_temp_dir(), 'read');
$shared = (new Filesystem())->sharedGet($file);
unlink($file);

$fromProcess = new ReflectionMethod(Terminal::class, 'readFromProcess');
$silentProcess = $fromProcess->invoke(null, [PHP_BINARY, '-r', '']);

$command = new Command('empty');
$command->setCode(static fn (): int => 0);
$application = new Application();
$application->setAutoExit(false);
$testers = [new CommandTester($command), new ApplicationTester($application)];
$testers[0]->execute([], ['capture_stderr_separately' => true]);
$testers[1]->run(['--silent' => true], ['capture_stderr_separately' => true]);
foreach ($testers as $tester) {
    foreach ([true, false] as $normalize) {
        if (!is_string($tester->getDisplay($normalize)) || !is_string($tester->getErrorOutput($normalize))) {
            return false;
        }
    }
}

return $shared === '' && $silentProcess === '' && (new Request(content: fopen('php://memory', 'r')))->getContent() === '';
