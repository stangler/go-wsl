import { useForm, Link } from '@inertiajs/react';
import { useEffect } from 'react';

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

// サーバーの日時（例: 2026-12-07T00:00:00Z）を、datetime-local の入力欄で
// 表示できる形式（例: 2026-12-07T09:00、ブラウザのローカル時刻）に変換する。
function toInputValue(iso: string | null): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return '';
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export default function Edit({ article }: Props) {
    const { data, setData, put, processing, errors, transform } = useForm({
        title: article.title,
        body: article.body,
        published_at: toInputValue(article.published_at),
    });

    useEffect(() => {
        setData({
            title: article.title,
            body: article.body,
            published_at: toInputValue(article.published_at),
        });
    }, [article]);

    // 送る前に UTC の ISO 形式（...Z）へ変換する。空のときは項目ごと送らない（元の値を保持）。
    transform((formData) => {
        const { published_at, ...rest } = formData;
        return published_at ? { ...rest, published_at: new Date(published_at).toISOString() } : rest;
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        put(`/articles/${article.id}`);
    };

    return (
        <div>
            <h1>記事編集</h1>
            <form onSubmit={submit}>
                <div>
                    <label htmlFor="title">タイトル</label>
                    <input
                        id="title"
                        type="text"
                        value={data.title}
                        onChange={(e) => setData('title', e.target.value)}
                    />
                    {errors.title && <p>{errors.title}</p>}
                </div>
                <div>
                    <label htmlFor="body">本文</label>
                    <textarea id="body" rows={6} value={data.body} onChange={(e) => setData('body', e.target.value)} />
                    {errors.body && <p>{errors.body}</p>}
                </div>
                <div>
                    <label htmlFor="published_at">公開日時</label>
                    <input
                        id="published_at"
                        type="datetime-local"
                        value={data.published_at}
                        onChange={(e) => setData('published_at', e.target.value)}
                    />
                    {errors.published_at && <p>{errors.published_at}</p>}
                </div>
                <button type="submit" disabled={processing}>
                    更新する
                </button>
            </form>
            <p>
                <Link href={`/articles/${article.id}`}>表示へ戻る</Link>
            </p>
            <p>
                <Link href="/articles">一覧へ戻る</Link>
            </p>
        </div>
    );
}
