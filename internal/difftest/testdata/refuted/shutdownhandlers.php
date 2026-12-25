<?php

use Symfony\Component\ErrorHandler\ErrorHandler;

$handled = [];
$undefined = [];
foreach (['Allowed memory', 'Maximum execution time of', 'other'] as $message) {
    $handler = ErrorHandler::register(new ErrorHandler());
    $handler->throwAt(0, true);
    set_exception_handler(static function (Throwable $error) use (&$handled): void {
        $handled[] = $error::class;
    });
    set_error_handler(static function (int $level, string $text) use (&$undefined): bool {
        $undefined[] = $text;

        return true;
    });
    ErrorHandler::handleFatalError(['type' => E_ERROR, 'message' => $message, 'file' => '', 'line' => 1]);
    restore_error_handler();
    restore_error_handler();
    while (get_exception_handler() !== null) {
        restore_exception_handler();
    }
}

return $undefined === [] && $handled === [
    Symfony\Component\ErrorHandler\Error\OutOfMemoryError::class,
    Symfony\Component\ErrorHandler\Error\MaxExecutionTimeError::class,
    Symfony\Component\ErrorHandler\Error\FatalError::class,
];
