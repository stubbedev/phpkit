<?php

final class FoundHandler
{
    public static function find(): mixed
    {
        $handler = $previousHandler = null;
        $sameHandlerLimit = 10;

        while (!is_array($handler) || !$handler[0] instanceof self) {
            $handler = get_exception_handler();

            if (!$handler) {
                break;
            }
            restore_exception_handler();

            if ($handler !== $previousHandler) {
                $previousHandler = $handler;
            } elseif (0 === --$sameHandlerLimit) {
                $handler = null;
                break;
            }
        }

        return $handler;
    }

    public function handle(\Throwable $error): void {}

    public static function handleStatically(\Throwable $error): void {}
}

final class CallableHandler
{
    public function __invoke(\Throwable $error): void {}
}

$object = new FoundHandler();
$others = ['var_dump', [FoundHandler::class, 'handleStatically'], 'FoundHandler::handleStatically', static function (\Throwable $error): void {}, new CallableHandler()];
$found = true;
foreach ([[], [[$object, 'handle']]] as $own) {
    foreach ($others as $other) {
        foreach ([...$own, $other] as $handler) {
            set_exception_handler($handler);
        }
        $handler = FoundHandler::find();
        $found = $found && (!$handler || $handler[0] instanceof FoundHandler);
        while (get_exception_handler()) {
            restore_exception_handler();
        }
    }
}

return $found;
