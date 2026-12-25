<?php

use Symfony\Component\HttpFoundation\Session\Storage\Handler\MongoDbSessionHandler;

if (!class_exists(MongoDB\Driver\Manager::class)) {
    class_alias(ArrayObject::class, MongoDB\Driver\Manager::class);
}
$manager = (new ReflectionClass(MongoDB\Driver\Manager::class))->newInstance();
$handler = new MongoDbSessionHandler($manager, ['database' => 'app', 'collection' => 'sessions']);
$timed = new MongoDbSessionHandler($manager, ['database' => 'app', 'collection' => 'sessions', 'ttl' => 5]);
foreach ([[], ['database' => 'app'], ['collection' => 'sessions']] as $incomplete) {
    try {
        new MongoDbSessionHandler($manager, $incomplete);

        return false;
    } catch (InvalidArgumentException) {
    }
}
$unset = array_filter(
    (new ReflectionClass(MongoDbSessionHandler::class))->getProperties(ReflectionProperty::IS_PRIVATE),
    static fn (ReflectionProperty $property): bool => !$property->isInitialized($handler) || !$property->isInitialized($timed),
);

return $unset === [];
