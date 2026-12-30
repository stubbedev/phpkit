<?php

namespace App\Controller;

use Symfony\Bridge\Twig\Attribute\Template;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\DependencyInjection\Attribute\Autowire;
use Symfony\Component\DependencyInjection\ContainerInterface;
use Symfony\Component\Routing\Attribute\Route;
use Symfony\Component\Routing\Generator\UrlGeneratorInterface;
use Symfony\Component\Translation\TranslatableMessage;
use Symfony\Contracts\Translation\TranslatorInterface;
use Twig\Environment;

use function Symfony\Component\Translation\t;

#[Route('/blog', name: 'blog_')]
class BlogController extends AbstractController
{
    public const NAME = 'constant';

    public function __construct(
        #[Autowire(service: 'app.mailer')] private object $mailer,
        #[Autowire(param: 'app.locale')] private string $locale,
        #[Autowire(env: 'APP_SECRET')] private string $secret,
    ) {}

    #[Route('/', name: 'index')]
    #[Route('/list', 'list')]
    public function index(Environment $twig): object
    {
        $twig->render('blog/show.html.twig');

        return $this->render('blog/show.html.twig', ['url' => $this->generateUrl('blog_index')]);
    }

    #[Route('/unnamed')]
    #[Route('/unnamed/again')]
    #[Route('/named', name: 'between')]
    #[Route('/unnamed/more')]
    #[Template('blog/show.html.twig')]
    public function showAction(ContainerInterface $container, UrlGeneratorInterface $url, TranslatorInterface $say): array
    {
        $container->get('app.mail');
        $container->has(id: 'app.spy');
        $container->getParameter('app.limits');
        $this->getParameter('inline.one');
        $url->generate('imprint');
        $this->redirectToRoute('app_invoked');
        $say->trans('cart.items.one');

        return [t('Log in'), new TranslatableMessage('Terms & more'), strlen('imprint')];
    }

    #[Route('/constant', name: self::NAME)]
    public function constant(): void {}

    #[Route(['en' => '/hello', 'da' => '/hej'], name: 'hello')]
    public function hello(): void {}

    public function noRoute(): void {}
}
