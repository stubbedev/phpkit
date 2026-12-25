<?php
namespace StatedCallbacks;
class Handler
{
    public function short(string $text): string { return $text; }
    public function long(string $text, int $phase, int $more): string { return $text . $phase . $more; }
    public static function full(string $text, int $phase): string { return $text . $phase; }
    public function __invoke(string $text): string { return $text; }
}
function buffered(callable $callback): void { ob_start($callback); }
function bufferedLong(Handler $handler): void { ob_start([$handler, 'long']); }
function bufferedBuiltin(): void { ob_start('strtoupper'); }
function bufferedClosure(): void { ob_start(static fn (int $text): string => (string) $text); }
function bufferedWell(Handler $handler): void
{
    ob_start();
    ob_start([$handler, 'short']);
    ob_start('StatedCallbacks\Handler::full');
    ob_start($handler);
    ob_start($handler->short(...));
    ob_start(static fn (string $text): string => $text);
}
function parsed(\XMLParser $parser): void { xml_set_character_data_handler($parser, static function (string $text): void { echo $text; }); }
function parsedWell(\XMLParser $parser): void
{
    xml_set_character_data_handler($parser, static function (\XMLParser $from, string $text): void { echo $text; });
    xml_set_element_handler($parser, static function (\XMLParser $from, string $name, array $attributes): void { echo $name, count($attributes); }, null);
}
function subscribed(\Redis $redis): void { $redis->subscribe(['a'], static function (string $message): void { echo $message; }); }
function subscribedWell(\Redis $redis): void { $redis->subscribe(['a'], static function (\Redis $from, string $channel, string $message): void { echo $message; }); }
function atEnd(callable $callback): void { register_shutdown_function($callback); }
function atEndWithout(): void { register_shutdown_function(static function (string $text): void { echo $text; }); }
/** @param callable(): void $done */
function atEndWell(callable $done): void { register_shutdown_function(static function (string $text): void { echo $text; }, 'a'); register_shutdown_function($done); }
function applied(): void { iterator_apply(new \ArrayIterator([1]), static fn (int $given): bool => $given > 0); }
function appliedWell(): void { iterator_apply(new \ArrayIterator([1]), static fn (int $given): bool => $given > 0, [1]); }
function called(callable $callback): mixed { return call_user_func($callback); }
function started(callable $callback): \Fiber { return new \Fiber($callback); }
function removed(callable $callback): bool { return spl_autoload_unregister($callback); }
