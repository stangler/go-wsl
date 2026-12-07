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
    articles: Article[];
}

function statusBadge(publishedAt: string | null): string {
    if (!publishedAt) return '未公開';
    const now = new Date();
    const pub = new Date(publishedAt);
    if (pub <= now) return '公開済み';
    return '公開予定';
}

export default function All({ articles }: Props) {
    return (
        <div>
            <h1>記事一覧（全件・管理用）</h1>
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>タイトル</th>
                        <th>状態</th>
                        <th>公開日時</th>
                        <th></th>
                    </tr>
                </thead>
                <tbody>
                    {articles.map((article) => (
                        <tr key={article.id}>
                            <td>{article.id}</td>
                            <td>{article.title}</td>
                            <td>{statusBadge(article.published_at)}</td>
                            <td>{article.published_at ?? '-'}</td>
                            <td>
                                <Link href={`/articles/${article.id}`}>表示</Link>{' '}
                                <Link href={`/articles/${article.id}/edit`}>編集</Link>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
            {articles.length === 0 && <p>記事なし</p>}
            <p>
                <Link href="/articles">公開済み一覧へ</Link>
            </p>
        </div>
    );
}
