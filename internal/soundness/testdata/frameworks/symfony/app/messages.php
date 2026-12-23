<?php

namespace App;

use Symfony\Component\Cache\Adapter\ArrayAdapter;
use Symfony\Component\EventDispatcher\EventDispatcher;
use Symfony\Component\Messenger\Attribute\AsMessageHandler;
use Symfony\Component\Messenger\Envelope;
use Symfony\Component\Messenger\Handler\HandlersLocator;
use Symfony\Component\Messenger\HandleTrait;
use Symfony\Component\Messenger\MessageBus;
use Symfony\Component\Messenger\MessageBusInterface;
use Symfony\Component\Messenger\Middleware\HandleMessageMiddleware;
use Symfony\Component\Messenger\Stamp\BusNameStamp;
use Symfony\Component\Messenger\Stamp\DelayStamp;
use Symfony\Component\Serializer\Encoder\JsonEncoder;
use Symfony\Component\Serializer\Normalizer\ArrayDenormalizer;
use Symfony\Component\Serializer\Normalizer\ObjectNormalizer;
use Symfony\Component\Serializer\Serializer;
use Symfony\Contracts\Cache\ItemInterface;

final class CountPages
{
    public function __construct(public int $pages)
    {
    }
}

final class Publish
{
}

final class Published
{
}

#[AsMessageHandler]
final class CountPagesHandler
{
    public function __invoke(CountPages $message): int
    {
        return $message->pages + 1;
    }
}

#[AsMessageHandler]
final class PublishHandler
{
    public function __invoke(Publish $message): void
    {
    }
}

final class Bus
{
    use HandleTrait;

    public function __construct(MessageBusInterface $bus)
    {
        $this->messageBus = $bus;
    }

    public function count(int $pages): int
    {
        $counted = $this->handle(new CountPages($pages % 100));

        return $counted;
    }

    public function publish(): void
    {
        $nothing = $this->handle(new Publish());
    }
}

function handles(int $pages): void
{
    $bus = new Bus(new MessageBus([new HandleMessageMiddleware(new HandlersLocator([
        CountPages::class => [new CountPagesHandler()],
        Publish::class => [new PublishHandler()],
    ]))]));
    $counted = $bus->count($pages);
    $bus->publish();
}

function envelopes(int $delay): void
{
    $envelope = new Envelope(new Publish(), [new DelayStamp($delay)]);
    $last = $envelope->last(DelayStamp::class);
    $none = $envelope->last(BusNameStamp::class);
    $stamps = $envelope->all(DelayStamp::class);
    $every = $envelope->all();
    $message = $envelope->getMessage();
}

function dispatches(): void
{
    $dispatcher = new EventDispatcher();
    $event = $dispatcher->dispatch(new Published());
    $named = $dispatcher->dispatch(new Published(), 'published');
}

function serializes(string $title, int $pages): void
{
    $serializer = new Serializer([new ArrayDenormalizer(), new ObjectNormalizer()], [new JsonEncoder()]);
    $json = $serializer->serialize(new Report('t', $pages), 'json');
    $report = $serializer->deserialize($json, Report::class, 'json');
    $reports = $serializer->deserialize('[' . $json . ',' . $json . ']', Report::class . '[]', 'json');
    $denormalized = $serializer->denormalize(['title' => $title], Report::class);
}

function caches(int $number): void
{
    $cache = new ArrayAdapter();
    $value = $cache->get('number', fn (ItemInterface $item): int => $number);
    $again = $cache->get('number', fn (): int => $number);
    $list = $cache->get('list', fn (): array => [$number]);
}
