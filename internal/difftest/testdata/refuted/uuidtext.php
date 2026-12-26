<?php

use Symfony\Component\Uid\UuidV1;

$time = new DateTimeImmutable('@1700000000');
$node = new UuidV1();

return array_all([[null, null], [$time, null], [null, $node], [$time, $node]], static function (array $given): bool {
    $uuid = UuidV1::generate(...$given);

    return UuidV1::isValid($uuid)
        && ($given[0] === null || (new UuidV1($uuid))->getDateTime() == $given[0])
        && ($given[1] === null || (new UuidV1($uuid))->getNode() === $given[1]->getNode());
});
