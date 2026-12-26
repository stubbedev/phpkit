<?php

use Symfony\Component\Uid\Ulid;
use Symfony\Component\Uid\Uuid47Transformer;
use Symfony\Component\Uid\UuidV7;

$undefined = [];
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined[] = $message;

    return true;
});
$made = array_all([Ulid::class, UuidV7::class], static function (string $class): bool {
    $made = [];
    $class::generate(new DateTimeImmutable('9999-01-01'));
    for ($i = 0; $i < 50; ++$i) {
        $made[] = $class::generate();
    }
    $class::generate(new DateTimeImmutable());

    return array_all($made, static fn (string $uid): bool => $class::isValid($uid)) && count(array_unique($made)) === 50;
});

$transformer = new Uuid47Transformer(random_bytes(16));
$uuid = new UuidV7();
$same = $uuid->equals($transformer->decode($transformer->encode($uuid)));
$silent = $undefined === [];

$refused = false;
try {
    (new ReflectionMethod($transformer, 'transform'))->invoke(null, 'no hexadecimal digits', str_repeat('a', 16), '4');
} catch (TypeError $error) {
    $refused = str_starts_with($error->getMessage(), 'Unsupported operand types');
}
restore_error_handler();

return $silent && $made && $same && $refused;
