<?php

namespace Doctrine\ORM\Mapping {
    #[\Attribute] class Entity { public function __construct(public ?string $repositoryClass = null) {} }
    #[\Attribute] class HasLifecycleCallbacks {}
    #[\Attribute] class PrePersist {}
    #[\Attribute] class EntityListeners { public function __construct(public array $value = []) {} }
}

namespace Doctrine\Common { interface EventSubscriber { public function getSubscribedEvents(); } }

namespace Doctrine\Bundle\DoctrineBundle\Attribute {
    #[\Attribute] class AsDoctrineListener { public function __construct(public string $event) {} }
    #[\Attribute] class AsEntityListener { public function __construct(public ?string $event = null, public ?string $method = null, public ?bool $lazy = null, public ?string $entityManager = null, public ?string $entity = null) {} }
}

namespace Doctrine\Migrations { abstract class AbstractMigration { abstract public function up($schema): void; public function down($schema): void {} } }
