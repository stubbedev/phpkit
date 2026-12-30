<?php

namespace Psr\EventDispatcher {
    interface EventDispatcherInterface { public function dispatch(object $event); }
}

namespace Symfony\Component\EventDispatcher {
    interface EventDispatcherInterface extends \Psr\EventDispatcher\EventDispatcherInterface
    {
        public function addListener(string $eventName, callable|array $listener, int $priority = 0): void;
        public function dispatch(object $event, ?string $eventName = null): object;
    }
    interface EventSubscriberInterface { public static function getSubscribedEvents(): array; }
}

namespace Symfony\Component\EventDispatcher\Attribute {
    #[\Attribute(\Attribute::TARGET_CLASS | \Attribute::TARGET_METHOD | \Attribute::IS_REPEATABLE)]
    class AsEventListener { public function __construct(public ?string $event = null, public ?string $method = null, public int $priority = 0, public ?string $dispatcher = null) {} }
}

namespace Symfony\Component\Messenger {
    interface MessageBusInterface { public function dispatch(object $message, array $stamps = []): object; }
}

namespace Symfony\Component\Messenger\Attribute {
    #[\Attribute(\Attribute::TARGET_CLASS | \Attribute::TARGET_METHOD | \Attribute::IS_REPEATABLE)]
    class AsMessageHandler { public function __construct(public ?string $bus = null, public ?string $fromTransport = null, public ?string $handles = null, public ?string $method = null, public int $priority = 0) {} }
}

namespace Symfony\Component\Console\Attribute {
    #[\Attribute(\Attribute::TARGET_CLASS)]
    class AsCommand { public function __construct(public string $name, public ?string $description = null) {} }
}

namespace Symfony\Component\Console\Command {
    class Command
    {
        public function __construct(?string $name = null) {}
        protected function configure() {}
        protected function execute($input, $output): int { return 0; }
        public function run($input, $output): int { return $this->execute($input, $output); }
    }
}

namespace Symfony\Component\Console {
    class Application { public function find(string $name): Command\Command { return new Command\Command($name); } }
}

namespace Symfony\Component\Scheduler\Attribute {
    #[\Attribute]
    class AsCronTask { public function __construct(public string $expression, public ?string $timezone = null, public ?int $jitter = null, public array|string|null $arguments = null, public string $schedule = 'default', public ?string $method = null) {} }
}

namespace Symfony\Component\Routing\Attribute {
    #[\Attribute]
    class Route { public function __construct(public string|array|null $path = null, public ?string $name = null, public array $requirements = [], public array $options = [], public array $defaults = [], public ?string $host = null, array|string $methods = []) {} }
}

namespace Symfony\Component\Security\Core\Authorization {
    interface AuthorizationCheckerInterface { public function isGranted(mixed $attribute, mixed $subject = null): bool; }
}

namespace Symfony\Component\Security\Core\Authorization\Voter {
    interface VoterInterface { public function vote($token, mixed $subject, array $attributes): int; }
    abstract class Voter implements VoterInterface
    {
        public function vote($token, mixed $subject, array $attributes): int { return $this->supports($attributes[0], $subject) && $this->voteOnAttribute($attributes[0], $subject, $token) ? 1 : -1; }
        abstract protected function supports(string $attribute, mixed $subject): bool;
        abstract protected function voteOnAttribute(string $attribute, mixed $subject, $token): bool;
    }
}

namespace Symfony\Component\Security\Http\Attribute {
    #[\Attribute]
    class IsGranted { public function __construct(public string $attribute, public $subject = null) {} }
}

namespace Symfony\Component\Validator {
    abstract class Constraint { public function validatedBy(): string { return static::class . 'Validator'; } }
    interface ConstraintValidatorInterface { public function validate(mixed $value, Constraint $constraint); }
}

namespace Symfony\Component\Form {
    interface FormTypeInterface { public function buildForm($builder, array $options): void; }
    abstract class AbstractType implements FormTypeInterface
    {
        public function buildForm($builder, array $options): void {}
        public function configureOptions($resolver): void {}
    }
    interface DataTransformerInterface { public function transform(mixed $value): mixed; public function reverseTransform(mixed $value): mixed; }
}

namespace Symfony\Contracts\Service\Attribute {
    #[\Attribute]
    class Required {}
}

namespace Symfony\Component\DependencyInjection\Loader\Configurator {
    abstract class AbstractConfigurator {}
    abstract class AbstractServiceConfigurator extends AbstractConfigurator
    {
        public function set(?string $id, ?string $class = null): ServiceConfigurator { return new ServiceConfigurator(); }
    }
    class ServicesConfigurator extends AbstractConfigurator
    {
        public function set(?string $id, ?string $class = null): ServiceConfigurator { return new ServiceConfigurator(); }
    }
    class ServiceConfigurator extends AbstractServiceConfigurator
    {
        public function tag(string $name, array $attributes = []): static { return $this; }
        public function call(string $method, array $arguments = []): static { return $this; }
        public function factory(string|array $factory): static { return $this; }
    }
    class ContainerConfigurator { public function services(): ServicesConfigurator { return new ServicesConfigurator(); } }
}

namespace Symfony\Component\BrowserKit {
    abstract class AbstractBrowser { public function request(string $method, string $uri, array $parameters = []): object { return new \stdClass(); } }
}

namespace Symfony\Bundle\FrameworkBundle {
    class KernelBrowser extends \Symfony\Component\BrowserKit\AbstractBrowser {}
}

namespace Symfony\Bundle\FrameworkBundle\Test {
    abstract class WebTestCase { protected static function createClient(): \Symfony\Bundle\FrameworkBundle\KernelBrowser { return new \Symfony\Bundle\FrameworkBundle\KernelBrowser(); } }
}

namespace Symfony\Bundle\FrameworkBundle\Controller {
    abstract class AbstractController
    {
        protected function createForm(string $type, mixed $data = null, array $options = []): object { return new \stdClass(); }
        protected function forward(string $controller, array $path = [], array $query = []): object { return new \stdClass(); }
        protected function denyAccessUnlessGranted(mixed $attribute, mixed $subject = null): void {}
    }
}

namespace Twig\Extension {
    interface ExtensionInterface { public function getFilters(); }
    abstract class AbstractExtension implements ExtensionInterface { public function getFilters() { return []; } }
}
