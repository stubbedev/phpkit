<?php

namespace Cake\Controller { class Controller { public function initialize(): void {} public function redirect(string $url): void {} } }
namespace Cake\Datasource { interface EntityInterface {} }
namespace Cake\ORM {
    class Entity implements \Cake\Datasource\EntityInterface { public function __get(string $name): mixed { return null; } }
    class Table { public function find(string $type = 'all'): object { return new \stdClass(); } }
}
namespace Cake\Event {
    interface EventListenerInterface { public function implementedEvents(): array; }
    class Event { public function __construct(string $name) {} }
}
namespace Cake\Mailer { class Mailer { public function send(?string $action = null): array { return []; } } }
namespace Cake\TestSuite { trait IntegrationTestTrait { public function get(string $url): void {} } }
