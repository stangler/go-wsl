import { Link } from '@inertiajs/react';

interface Article {
    id: number;
    title: string;
    body: string;
    published_at: string | null;
    created_at: string;
    updated_at: string;
}

interface Props {
    article: Article;
}

export default function Show({ article }: Props) {
    return (
        <div>
            <h1>{article.title}</h1>
            <p>{article.body}</p>
            <p>
                <Link href={`/articles/${article.id}/edit`}>編集</Link>
            </p>
            <p>
                <Link href="/articles">一覧へ戻る</Link>
            </p>
        </div>
    );
}
