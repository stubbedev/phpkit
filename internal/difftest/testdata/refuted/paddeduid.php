<?php

use Symfony\Component\Uid\AbstractUid;
use Symfony\Component\Uid\Exception\InvalidArgumentException;
use Symfony\Component\Uid\Ulid;

final class BinaryUid extends AbstractUid
{
    public function __construct(private string $binary) {}

    public static function isValid(string $uid): bool
    {
        return true;
    }

    public static function fromString(string $uid): static
    {
        return new self($uid);
    }

    public function toBinary(): string
    {
        return $this->binary;
    }
}

$padded = array_all(range(0, 40), static function (int $length): bool {
    $uid = new BinaryUid(str_repeat("\0", $length));

    return strlen($uid->toBase32()) >= 26 && strlen($uid->toRfc4122()) >= 4;
});
$whole = array_all([Ulid::generate(), str_repeat('0', 26), '7' . str_repeat('Z', 25)], static fn (string $ulid): bool => strlen((new Ulid($ulid))->toBinary()) === 16);

try {
    new Ulid(str_repeat('Z', 26));
} catch (InvalidArgumentException) {
    return $padded && $whole;
}

return false;
