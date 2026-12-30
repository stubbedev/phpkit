<?php

namespace App\Controller;

use App\Form\PostType;
use App\Message\OrderPaid;
use App\Message\SendInvoice;
use App\Service\Reports;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\EventDispatcher\EventDispatcherInterface;
use Symfony\Component\Messenger\MessageBusInterface;
use Symfony\Component\Routing\Attribute\Route;
use Symfony\Component\Security\Http\Attribute\IsGranted;

#[Route('/posts', name: 'post_')]
final class PostController extends AbstractController
{
    public function __construct(private MessageBusInterface $bus, private EventDispatcherInterface $events)
    {
    }

    #[Route('/{id}', name: 'show', methods: ['GET'])]
    public function show(int $id, Reports $reports): object
    {
        $this->denyAccessUnlessGranted('view', $id);

        return $this->createForm(PostType::class);
    }

    #[Route('/{id}/pay', methods: 'POST')]
    #[IsGranted('pay')]
    public function pay(int $id): object
    {
        $this->bus->dispatch(new SendInvoice($id));
        $this->events->dispatch(new OrderPaid(), 'order.paid');

        return $this->forward('App\Controller\Status::index');
    }

    public function helper(): void
    {
    }
}
