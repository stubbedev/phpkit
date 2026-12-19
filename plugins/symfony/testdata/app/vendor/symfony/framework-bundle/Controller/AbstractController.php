<?php
namespace Symfony\Bundle\FrameworkBundle\Controller;

use Psr\Container\ContainerInterface;
use Symfony\Component\Form\FormBuilderInterface;
use Symfony\Component\Form\FormInterface;
use Symfony\Contracts\Service\ServiceSubscriberInterface;

abstract class AbstractController implements ServiceSubscriberInterface
{
    public static function getSubscribedServices(): array
    {
        return [];
    }

    protected ContainerInterface $container;

    protected function getParameter(string $name): array|bool|string|int|float|\UnitEnum|null
    {
        return null;
    }

    protected function createForm(string $type, mixed $data = null, array $options = []): FormInterface
    {
        throw new \LogicException();
    }

    protected function createFormBuilder(mixed $data = null, array $options = []): FormBuilderInterface
    {
        throw new \LogicException();
    }
}
