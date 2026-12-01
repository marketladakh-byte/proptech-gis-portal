import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  title: '청주·오창 GIS 프롭테크 포털 | 안전 매물 탐색',
  description:
    'Map-First 3-Zone GIS 부동산 플랫폼 — 멀티 지도 엔진, 권리분석 안전 신호등, AI 자연어 검색, 500m 반경 필터',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="ko">
      <body className="overflow-hidden bg-surface-canvas text-surface-text-primary antialiased">
        {children}
      </body>
    </html>
  );
}
