<?php

use Symfony\Component\ErrorHandler\ErrorHandler;

final class OtherExceptionHandler
{
    public function handle(\Throwable $exception): void {}

    public static function handleStatically(\Throwable $exception): void {}
}

final class OwnErrorHandler extends ErrorHandler {}

$levels = new \ReflectionProperty(ErrorHandler::class, 'levels');
if (!$levels->isPrivate() || (string) $levels->getType() !== 'array') {
    return false;
}

$reserved = new \ReflectionProperty(ErrorHandler::class, 'reservedMemory');
$before = get_exception_handler();
$told = [];
$tell = static function (\Throwable $exception) use (&$told): void {
    $told[] = $exception->getMessage();
};
$others = [null, static function (): void {}, 'var_dump', [new OtherExceptionHandler(), 'handle'], [OtherExceptionHandler::class, 'handleStatically'], 'OtherExceptionHandler::handleStatically'];
$messages = ['Allowed memory size', 'Out of memory', 'Maximum execution time of 1', 'Uncaught'];
foreach ([ErrorHandler::class, OwnErrorHandler::class] as $class) {
    foreach ($others as $other) {
        foreach ($messages as $message) {
            $handler = new $class();
            $handler->setExceptionHandler($tell);
            set_exception_handler([$handler, 'handleException']);
            if ($other !== null) {
                set_exception_handler($other);
            }
            $reserved->setValue(null, 'x');
            ErrorHandler::handleFatalError(['type' => $other === null ? E_ERROR : E_NOTICE, 'message' => $message, 'file' => __FILE__, 'line' => 1]);
            while (get_exception_handler() !== $before) {
                restore_exception_handler();
            }
        }
    }
}

return $told === array_merge(...array_fill(0, 2, array_map(static fn(string $message): string => 'Error: ' . $message, $messages)));
