<?php

use Psr\Log\LogLevel;
use Symfony\Component\ErrorHandler\BufferingLogger;
use Symfony\Component\ErrorHandler\ErrorHandler;

function flushesBootstrappedLogs(bool $registered): bool
{
    $logger = new BufferingLogger();
    $handler = new ErrorHandler($logger);
    if ($registered) {
        ErrorHandler::register($handler);
    }
    $handler->__construct();
    $logger->log(LogLevel::INFO, 'kept', ['exception' => new \ErrorException('kept', 0, \E_DEPRECATED)]);
    $previous = $handler->setLoggers([\E_DEPRECATED => [null]]);
    if ($registered) {
        restore_exception_handler();
        restore_error_handler();
    }

    return $previous[\E_DEPRECATED][0] === $logger && $logger->cleanLogs() === [];
}

return (new \ReflectionProperty(ErrorHandler::class, 'bootstrappingLogger'))->isPrivate()
    && flushesBootstrappedLogs(false)
    && flushesBootstrappedLogs(true);
