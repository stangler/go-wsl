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

export default function Index({ articles }: Props) {
    // map / filter の例: タイトル一覧の配列化と、本文が30文字以上の記事の抽出
    const titles = articles.map((a) => a.title);
    const longBodyArticles = articles.filter((a) => a.body.length >= 30);

    return (
        <div>
            <h1>記事一覧</h1>
            <ul>
                {articles.map((article) => (
                    <li key={article.id}>
                        <Link href={`/articles/${article.id}`}>{article.title}</Link>
                    </li>
                ))}
            </ul>
            {articles.length === 0 && <p>記事なし</p>}

            <h2>タイトル一覧（map の例）</h2>
            <ul>
                {titles.map((title, i) => (
                    <li key={i}>{title}</li>
                ))}
            </ul>

            <h2>本文が30文字以上の記事（filter の例）</h2>
            <ul>
                {longBodyArticles.map((article) => (
                    <li key={article.id}>{article.title}</li>
                ))}
            </ul>

            <p>
                <Link href="/articles/create">新規作成</Link>
            </p>
            <p>
                <Link href="/articles/all">全件表示（管理用）</Link>
            </p>
        </div>
    );
}
