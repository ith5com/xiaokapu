// 所有图形都在这里：i- 开头是线条图标，a- 开头是彩色图形。
// 商品图标的名称要和后端 products.go 的 productIcons 保持一致。
export const productArt = ['spark', 'bolt', 'gem', 'crown', 'gift', 'key', 'music', 'game', 'book', 'cloud', 'card']

export const Icon = ({ name }: { name: string }) => <svg className="icon" aria-hidden="true"><use href={'#i-' + name} /></svg>
export const Art = ({ name }: { name: string }) => <svg className="art" aria-hidden="true"><use href={'#a-' + name} /></svg>

/** 图形定义，每个页面放一份。 */
export function Symbols() {
  return <svg className="definitions" aria-hidden="true"><defs>
<linearGradient id="star" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#7aecff"/><stop offset="46%" stopColor="#3a90ff"/><stop offset="78%" stopColor="#2055f4"/><stop offset="100%" stopColor="#3b48ff"/></linearGradient>
<linearGradient id="star2" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#cdfaff"/><stop offset="35%" stopColor="#8be4ff"/><stop offset="100%" stopColor="#2971ff"/></linearGradient>
<linearGradient id="star3" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#397dff"/><stop offset="100%" stopColor="#1028dd"/></linearGradient>
<linearGradient id="aqua" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#8af9f1"/><stop offset="33%" stopColor="#20dfcf"/><stop offset="67%" stopColor="#08afc4"/><stop offset="100%" stopColor="#0aa4d8"/></linearGradient>
<linearGradient id="aqua2" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#defffc"/><stop offset="50%" stopColor="#72f8df"/><stop offset="100%" stopColor="#23ced0"/></linearGradient>
<linearGradient id="aqua3" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#0cdac0"/><stop offset="50%" stopColor="#05b3c1"/><stop offset="100%" stopColor="#0a8ab9"/></linearGradient>
<linearGradient id="vio" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#dbbaff"/><stop offset="45%" stopColor="#9c66ff"/><stop offset="100%" stopColor="#6244ee"/></linearGradient>
<linearGradient id="vio2" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#ecddff"/><stop offset="50%" stopColor="#bf85ff"/><stop offset="100%" stopColor="#916bff"/></linearGradient>
<linearGradient id="vio3" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#aa69ff"/><stop offset="100%" stopColor="#5322e5"/></linearGradient>
<linearGradient id="gold" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#ffe599"/><stop offset="48%" stopColor="#ffba32"/><stop offset="100%" stopColor="#ff800c"/></linearGradient>
<linearGradient id="gold2" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#fff6ab"/><stop offset="50%" stopColor="#ffcf44"/><stop offset="100%" stopColor="#ff9b1c"/></linearGradient>
<linearGradient id="gold3" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#ffca4b"/><stop offset="50%" stopColor="#ff8920"/><stop offset="100%" stopColor="#f76813"/></linearGradient>
<linearGradient id="tick" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#a1efff"/><stop offset="50%" stopColor="#5698ff"/><stop offset="100%" stopColor="#3b64fb"/></linearGradient>
<linearGradient id="tickBack" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#7889ff"/><stop offset="50%" stopColor="#5870fc"/><stop offset="100%" stopColor="#6054e8"/></linearGradient>
<linearGradient id="tickSide" x1="0%" y1="0%" x2="78%" y2="100%"><stop offset="0%" stopColor="#369eff"/><stop offset="50%" stopColor="#1758f5"/><stop offset="100%" stopColor="#2549da"/></linearGradient>
<linearGradient id="cloud" x1="0%" y1="0%" x2="0%" y2="100%"><stop offset="0%" stopColor="#fff"/><stop offset="33%" stopColor="#f8fcff"/><stop offset="79%" stopColor="#e4f0ff"/><stop offset="100%" stopColor="#c9e0ff"/></linearGradient>
<path id="twinkle" d="M0-28C3-10 9-4 26 0 9 4 3 10 0 28-3 10-9 4-26 0-9-4-3-10 0-28Z"/>
<filter id="blur-sm" x="-50%" y="-80%" width="200%" height="260%"><feGaussianBlur stdDeviation="4"/></filter>
<filter id="blur-lg" x="-60%" y="-80%" width="220%" height="300%"><feGaussianBlur stdDeviation="9"/></filter>
<symbol id="i-user" viewBox="0 0 24 24"><circle cx="12" cy="7.5" r="4.25"/><path d="M3.75 21a8.25 7 0 0 1 16.5 0"/></symbol>
<symbol id="i-check" viewBox="0 0 24 24"><path d="m5 12 4.5 4.5L19 7"/></symbol>
<symbol id="i-close" viewBox="0 0 24 24"><path d="M5 5l14 14M19 5 5 19"/></symbol>
<symbol id="i-right" viewBox="0 0 24 24"><path d="M4 12h16m-7-7 7 7-7 7"/></symbol>
<symbol id="i-book" viewBox="0 0 24 24"><path d="M12 6c-3-2.1-6.5-2.1-10-1v14c3.5-1.1 7-1.1 10 1 3-2.1 6.5-2.1 10-1V5c-3.5-1.1-7-1.1-10 1Zm0 0v14"/></symbol>
<symbol id="i-help" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9.5"/><path d="M9.5 9.5a2.6 2.6 0 1 1 4.2 2.1c-1.1.8-1.7 1.2-1.7 2.1M12 17h.01"/></symbol>
<symbol id="i-mail" viewBox="0 0 24 24"><rect x="2" y="4.5" rx="3" width="20" height="15"/><path d="m3 6 7.6 6.05a2.3 2.3 0 0 0 2.8 0L21 6"/></symbol>
<symbol id="i-ticket" viewBox="0 0 24 24"><path d="M3 5h18a1 1 0 0 1 1 1v3.4a2.6 2.6 0 1 0 0 5.2V18a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1v-3.4a2.6 2.6 0 1 0 0-5.2V6a1 1 0 0 1 1-1ZM15 5v2m0 4v2m0 4v2"/></symbol>
<symbol id="i-doc" viewBox="0 0 24 24"><path d="M4.5 4a2 2 0 0 1 2-2h11a2 2 0 0 1 2 2v17.5l-3.75-2-3.75 2-3.75-2-3.75 2ZM8.5 7.5h7m-7 4.5H14"/></symbol>
<symbol id="i-shield" viewBox="0 0 24 24"><path d="M12 2.2c3 2 5.5 2.8 8.2 3.3v6.3c0 4.4-3.3 7.9-8.2 10-4.9-2.1-8.2-5.6-8.2-10V5.5C6.5 5 9 4.2 12 2.2Z"/><path d="m8.3 12 2.5 2.5 4.9-5"/></symbol>
<symbol id="i-scan" viewBox="0 0 24 24"><path d="M3 8V5a2 2 0 0 1 2-2h3m8 0h3a2 2 0 0 1 2 2v3m0 8v3a2 2 0 0 1-2 2h-3M8 21H5a2 2 0 0 1-2-2v-3M3 12h18"/></symbol>
<symbol id="i-clock" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9.5"/><path d="M12 6v6l4 2"/></symbol>
<symbol id="i-copy" viewBox="0 0 24 24"><rect x="8" y="8" rx="2.5" width="13" height="13"/><path d="M15 5V4a1.5 1.5 0 0 0-1.5-1.5h-9a2 2 0 0 0-2 2v9A1.5 1.5 0 0 0 4 15h1"/></symbol>
<symbol id="i-key" viewBox="0 0 24 24"><path d="M10.5 10a6 6 0 1 1 3.4 3.5L10 17H7v3H3v-4z"/><path d="M17.8 6.3h.01" strokeWidth="3"/></symbol>
<symbol id="i-refresh" viewBox="0 0 24 24"><path d="M21 4v6h-6M3 20v-6h6m12-4a9.2 9.2 0 0 0-16.9-2m-1.1 6a9.2 9.2 0 0 0 16.9 2"/></symbol>
<symbol id="a-alipay" viewBox="0 0 40 40">
 <rect width="40" height="40" rx="9" fill="#1677ff"/>
 <path fill="white" d="M18.2 5.5h4.4V10h10v2H22.6v4h8.1c-.85 4.1-2.6 7.3-4.55 10.15 5.85 2.1 9.75 2.87 13.85 3.43V32a8 8 0 0 1-.9 3.4c-4.3-1.4-9.35-3.6-15.5-6.55C15.5 37.7 4 35.5 4 28.45c0-5.85 6.6-8.12 13.6-6.25l5.52 1.78A22 22 0 0 0 25.9 18H8v-2h10.2v-4h-12v-2h12ZM20.65 27c-3.6-1.95-7.13-3.18-9.55-3.18-3.65 0-5.3 1.8-5.3 4.07 0 4.39 8.43 5.65 14.85-.89Z" fillRule="evenodd"/>
</symbol>
<symbol id="a-wechat" viewBox="0 0 40 40">
 <path fill="#09ba64" d="M9.1 31.2C4.3 28.3 1.6 24.1 1.6 19 1.6 10 9.9 3.4 20 3.4c6.4 0 12.1 2.8 15.4 7.1L18 20.4a1.76 1.76 0 0 1-1.9-.1L9.9 16a.65.65 0 0 0-.93.84l4.5 9.3c.65 1.2 1.8 1.35 2.95.5l20.1-14.55a13.45 13.45 0 0 1 1.9 6.9c0 8.9-8.3 15.6-18.4 15.6-1.9 0-3.9-.28-5.55-.78L8.9 37c-.82.45-1.36-.03-1.16-.8Z"/>
</symbol>
<symbol id="a-spark" viewBox="0 0 64 64">
 <path d="M30.3 4.8C31.7 13.8 35 24.4 50 28c3.6.9 3.5 5.2.1 6-15 3.5-17.9 13.7-20 23.7-.69 3.3-5.1 3.3-5.8-.1C21.9 46.3 18 37 4.3 34c-3.4-.8-3.4-5.3.1-6.1 14.1-3.1 18.4-12 20.2-23 1-3.6 5.1-3.3 5.7-.1Z" fill="url(#star)"/>
 <path d="M27.3 31V3q1.9-.15 3 2C32.1 17 38 25.3 50 28q2.6.6 2.75 3Z" fill="url(#star2)"/>
 <path d="M27.3 31Q39 31.8 52.75 31c0 1.3-.8 2.6-2.65 3-15 3.5-17.9 13.7-20 23.7q-.58 2.4-2.8 2.4Z" fill="url(#star3)"/>
 <path d="M27.3 31C18 30 9 31 2 31q0-2.3 2.4-3.1c14-3.1 18.4-12 20.2-23q.7-2.2 2.7-2.2Z" fill="url(#star2)" opacity=".63"/>
 <use href="#twinkle" transform="translate(51 11) scale(.33)" fill="url(#star)"/><use href="#twinkle" transform="translate(51 50) scale(.4)" fill="url(#star)"/>
</symbol>
<symbol id="a-bolt" viewBox="0 0 64 64">
 <path d="M35 4q1.5-1.8 4-1.8h8.8c2.7 0 4 2 2.3 4.6L38 24h14c3.7 0 4.3 3.4 2.3 5.3L22 60.5c-2.7 2.35-6 .3-4.95-3.1l6.6-18.2H10.7c-3.6 0-4.7-3.2-2.6-5.5Z" fill="url(#aqua)"/>
 <path d="M49.9 3q1.7 1.25.2 3.8L38 24l-27 9.3L35 4q1.5-1.8 4-1.8h8.8Z" fill="url(#aqua2)"/>
 <path d="m23.65 39.2 29.75-15q3.4 1.5.9 5.1L22 60.5q-2 1.8-3.9.4Z" fill="url(#aqua3)"/>
 <path d="m9.1 35.7 42-11.2-27.45 14.7H10.7q-2.1 0-2.9-1.8Z" fill="#96ffef" opacity=".54"/>
</symbol>
<symbol id="a-gem" viewBox="0 0 64 64">
 <path d="M5 25q-2-2.6-.1-5.5L14.3 7q1.1-1.6 4-1.6h27.4q2.8 0 4 1.6l9.5 12.5q2 2.5-.2 5.5L35 56.3q-3 4.5-6 0Z" fill="url(#vio)"/>
 <path d="M4 22q-.25-1.4.9-2.5L14.3 7q1.1-1.6 4-1.6h27.4q2.8 0 4 1.6l9.5 12.5Q60 20.6 60 22Z" fill="url(#vio2)"/>
 <path d="M19 22 15 6.4l3.3-1H32Z" fill="#a787f6"/><path d="M32 5.4 45 22l4-15.6-3.3-1Z" fill="#a069ff"/>
 <path d="M19 22 32 5.4 45 22Z" fill="#e4c7ff"/>
 <path d="m4 22 15 .05L31.7 58a4 4 0 0 1-2.7-1.7L5 25q-1-1.25-1-3Z" fill="url(#vio2)"/>
 <path d="M45 22h15q0 1.5-1 3L35 56.3Q33.7 58 32 58Z" fill="url(#vio3)"/>
 <path d="m19 22 13 35 13-35Z" fill="url(#vio)"/>
 <path d="M6 22h52M19 22 32 6l13 16" fill="none" stroke="white" strokeWidth="1.2" opacity=".62"/>
</symbol>
<symbol id="a-crown" viewBox="0 0 64 64">
 <path d="M4.6 19q-.25-4.1 3.8-2.2L20.5 25 29.8 7.5q2.2-3.3 4.4 0L43.5 25l12.1-8.2q4.2-1.9 3.8 2.2l-5.9 28H10.4Z" fill="url(#gold2)"/>
 <path d="m6 17 14.5 8 11.3 21.9H10.4L4.6 19q-.25-2.2 1.4-2Z" fill="url(#gold)"/>
 <path d="m58.4 16.9-14.9 8.1L32 47h21.5l5.9-28q0-2.1-1-2.1Z" fill="url(#gold3)"/>
 <path d="M20.5 25 29.8 7.5Q31 5.9 32 6v41Z" fill="#ffe08b"/>
 <path d="M43.5 25 34.2 7.5C33.6 6.4 33 6 32 6v41Z" fill="url(#gold)"/>
 <path d="m4.6 18 27.4 29L59.4 18l-5.9 29H10.4Z" fill="url(#gold3)" opacity=".58"/>
 <rect x="10.7" y="50" width="42.6" height="7" rx="3.5" fill="url(#gold3)"/>
 <path d="m32 21-5.5 8.5L32 38l5.5-8.5Z" fill="#fffaed"/>
 <circle cx="5.5" cy="16" r="4" fill="url(#gold)"/><circle cx="58.5" cy="16" r="4" fill="url(#gold)"/><circle cx="32" cy="6" r="4.3" fill="url(#gold)"/>
</symbol>
<symbol id="a-coupon" viewBox="0 0 160 160">
 <g transform="translate(23 52) rotate(13 55 34)">
 <rect width="112" height="62" y="4" rx="11" fill="#a09dfb" opacity=".35" filter="url(#blur-sm)"/>
 <rect width="111" height="62" rx="10" fill="url(#tickBack)"/>
 <path d="M11 9h88a3 3 0 0 1 3 3v38q0 3-3 3H11q-3 0-3-3V12q0-3 3-3Z" fill="none" stroke="#b7cdff" opacity=".7"/>
 </g>
 <g transform="translate(19 40) rotate(-17 56 31)">
 <path d="M0 10Q0 0 10 0h91q11 0 11 10v13q-15 8 0 16v14q0 10-10 10H10Q0 63 0 53V39q15-8 0-16Z" fill="url(#tickSide)" transform="translate(0 5)"/>
 
 <path d="M0 10Q0 0 10 0h91q11 0 11 10v13q-15 8 0 16v14q0 10-10 10H10Q0 63 0 53V39q15-8 0-16Z" fill="url(#tick)" stroke="#cbeeff" strokeWidth="1.5"/>
 <path d="M74 1v61" stroke="white" strokeOpacity=".85" strokeDasharray="3 5" strokeWidth="2.5" strokeLinecap="round"/>
 <path d="m41 13 5.7 11.2L59.5 26l-9.3 9.3L52.5 48 41 42l-11.5 6 2.3-12.7-9.3-9.3 12.8-1.8Z" stroke="#deeeff" strokeWidth="2.2" strokeLinejoin="round" fill="#fff"/>
 <path d="M87 21v21m7-21v21" stroke="white" strokeOpacity=".83" strokeLinecap="round" strokeWidth="3"/>
 </g>
 <use href="#twinkle" transform="translate(30 31) scale(.36)" fill="url(#gold2)"/><use href="#twinkle" transform="translate(139 117) scale(.27)" fill="#8d9bff"/>
</symbol>
<symbol id="i-grid" viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="9" rx="1.5"/><rect x="14" y="3" width="7" height="5" rx="1.5"/><rect x="14" y="12" width="7" height="9" rx="1.5"/><rect x="3" y="16" width="7" height="5" rx="1.5"/></symbol>
<symbol id="i-box" viewBox="0 0 24 24"><path d="m12 2.5 8.5 4.7v9.6L12 21.5l-8.5-4.7V7.2ZM3.7 7.3 12 12l8.3-4.7M12 12v9.4M7.8 4.9l8.4 4.7"/></symbol>
<symbol id="i-sliders" viewBox="0 0 24 24"><path d="M3 6h9m5 0h4M3 12h3m5 0h10M3 18h11m5 0h2"/><circle cx="14.5" cy="6" r="2.5"/><circle cx="8.5" cy="12" r="2.5"/><circle cx="16.5" cy="18" r="2.5"/></symbol>
<symbol id="i-history" viewBox="0 0 24 24"><path d="M3.5 4v5h5M3.9 9a9 9 0 1 1-.9 4M12 7.5V12l3 2"/></symbol>
<symbol id="i-yen" viewBox="0 0 24 24"><path d="m6 4 6 8 6-8M12 12v9M7 13h10M7 17h10"/></symbol>
<symbol id="i-chart" viewBox="0 0 24 24"><path d="M3 3v16a2 2 0 0 0 2 2h16M7 15l4-5 3.5 3L20 6"/></symbol>
<symbol id="i-bell" viewBox="0 0 24 24"><path d="M6 17V10.5a6 6 0 0 1 12 0V17l1.5 1.5h-15ZM10 21.5h4"/></symbol>
<symbol id="i-chat" viewBox="0 0 24 24"><path d="M4 4.5h16a1.5 1.5 0 0 1 1.5 1.5v10a1.5 1.5 0 0 1-1.5 1.5h-9L6 21.5v-4H4A1.5 1.5 0 0 1 2.5 16V6A1.5 1.5 0 0 1 4 4.5Z"/></symbol>
<symbol id="i-plus" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></symbol>
<symbol id="i-minus" viewBox="0 0 24 24"><path d="M5 12h14"/></symbol>
<symbol id="i-left" viewBox="0 0 24 24"><path d="M20 12H4m7-7-7 7 7 7"/></symbol>
<symbol id="i-chevron" viewBox="0 0 24 24"><path d="m9 5 7 7-7 7"/></symbol>
<symbol id="i-search" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7.5"/><path d="m16.5 16.5 5 5"/></symbol>
<symbol id="i-lock" viewBox="0 0 24 24"><rect x="4" y="10.5" width="16" height="11" rx="2.5"/><path d="M7.5 10.5V7a4.5 4.5 0 0 1 9 0v3.5M12 15v2.5"/></symbol>
<symbol id="i-external" viewBox="0 0 24 24"><path d="M14 4h6v6m0-6-9 9M18 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4"/></symbol>
<symbol id="i-logout" viewBox="0 0 24 24"><path d="M9.5 3.5H6a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h3.5M9 12h12m-5-5 5 5-5 5"/></symbol>
<symbol id="i-image" viewBox="0 0 24 24"><rect x="3" y="3.5" width="18" height="17" rx="3"/><circle cx="8.5" cy="9" r="1.7"/><path d="m4 18 5.5-5 3.5 3 3-2.5 4.5 4"/></symbol>
<symbol id="a-gift" viewBox="0 0 64 64">
 <rect x="10" y="27" width="44" height="32" rx="6" fill="url(#vio)"/><path d="M32 27h22v26a6 6 0 0 1-6 6H32Z" fill="url(#vio3)" opacity=".55"/>
 <path d="M32 19C18 20 9 14 13 8s15-3 19 11Zm0 0c14 1 23-5 19-11S36 5 32 19Z" fill="url(#gold)"/><path d="M30 17.5c-8-.5-14-4-12-7s8-1 12 7Zm4 0c8-.5 14-4 12-7s-8-1-12 7Z" fill="url(#gold3)" opacity=".7"/>
 <rect x="5.5" y="18" width="53" height="13" rx="4.5" fill="url(#vio2)"/><rect x="27" y="18" width="10" height="41" fill="url(#gold2)"/><path d="M9 21h16M39 21h15" stroke="#fff" strokeOpacity=".6" strokeWidth="1.5" strokeLinecap="round"/>
</symbol>
<symbol id="a-key" viewBox="0 0 64 64">
 <path d="m30 34 5-5 24 24q2 2 .7 4.3l-1.7 1.7h-6l-3-3v-4.5h-4.5L42 49v-4.5h-4.5Z" fill="url(#gold3)"/>
 <path fillRule="evenodd" d="M22 4a18 18 0 1 0 0 36 18 18 0 0 0 0-36Zm-4.5 8a5.5 5.5 0 1 1 0 11 5.5 5.5 0 0 1 0-11Z" fill="url(#gold)"/>
 <path d="M8.5 25A15 15 0 0 1 27 7.5" fill="none" stroke="#fff8d4" strokeWidth="2.6" strokeLinecap="round" opacity=".85"/><path d="m36 32 20 20" stroke="#ffe39a" strokeWidth="2.2" strokeLinecap="round"/>
 <use href="#twinkle" transform="translate(51 14) scale(.32)" fill="url(#gold2)"/>
</symbol>
<symbol id="a-music" viewBox="0 0 64 64">
 <path d="M21 15.5q0-4 3.8-4.9L51 4.5q5-1 5 4V41h-7.5V20L28.5 24.5V49H21Z" fill="url(#vio)"/><path d="M21 15.5q0-4 3.8-4.9L51 4.5q5-1 5 4v4.2L21 21Z" fill="url(#vio2)"/>
 <ellipse cx="18" cy="49.5" rx="11" ry="9" fill="url(#vio3)"/><ellipse cx="45.5" cy="42" rx="11" ry="9" fill="url(#vio3)"/><path d="M11 47q2-4 7-4M38.5 39.5q2-4 7-4" fill="none" stroke="#e8d4ff" strokeWidth="2.2" strokeLinecap="round" opacity=".8"/>
 <use href="#twinkle" transform="translate(10 17) scale(.27)" fill="url(#vio)"/>
</symbol>
<symbol id="a-game" viewBox="0 0 64 64">
 <path d="M19 18h26c9 0 13.5 7 15.5 18.5 2 11.5-1 17-7 17-5 0-7.5-4-11-8.5h-21c-3.5 4.5-6 8.5-11 8.5-6 0-9-5.5-7-17C5.5 25 10 18 19 18Z" fill="url(#tickSide)"/>
 <path d="M19 13.5h26c9 0 13.5 7 15.5 18.5 2 11.5-1 17-7 17-5 0-7.5-4-11-8.5h-21C18 45 15.5 49 10.5 49c-6 0-9-5.5-7-17C5.5 20.5 10 13.5 19 13.5Z" fill="url(#tick)"/>
 <path d="M9 23q3-6.5 10.5-6.5h25" fill="none" stroke="#fff" strokeOpacity=".7" strokeWidth="1.8" strokeLinecap="round"/><path d="M20 21.5v13M13.5 28h13" stroke="#fff" strokeWidth="5" strokeLinecap="round"/>
 <circle cx="45" cy="22.5" r="3.2" fill="url(#gold)"/><circle cx="50.5" cy="28" r="3.2" fill="#fff"/><circle cx="39.5" cy="28" r="3.2" fill="#fff"/><circle cx="45" cy="33.5" r="3.2" fill="#8af9f1"/>
</symbol>
<symbol id="a-book" viewBox="0 0 64 64">
 <path d="M10 13a8 8 0 0 1 8-8h32a4 4 0 0 1 4 4v46a4 4 0 0 1-4 4H18a8 8 0 0 1-8-8Z" fill="url(#aqua3)"/><path d="M15 50h36v6H18a3 3 0 0 1-3-6Z" fill="#effffd"/>
 <path d="M10 13a8 8 0 0 1 8-8h32a4 4 0 0 1 4 4v37a3 3 0 0 1-3 3H18a8 8 0 0 0-8 3.5Z" fill="url(#aqua)"/><path d="M10 13a8 8 0 0 1 8-8h2v44h-2a8 8 0 0 0-8 3.5Z" fill="url(#aqua2)"/>
 <path d="M27 18h18M27 26h12" stroke="#fff" strokeWidth="3.6" strokeLinecap="round"/><path d="M41 49h8v13l-4-3.5-4 3.5Z" fill="url(#gold)"/>
</symbol>
<symbol id="a-cloud" viewBox="0 0 64 64">
 <path d="M17 52a14 14 0 0 1-2-27.8A18.5 18.5 0 0 1 50.5 25 13.8 13.8 0 0 1 48 52Z" fill="url(#tickSide)"/><path d="M17 48a14 14 0 0 1-2-27.8A18.5 18.5 0 0 1 50.5 21 13.8 13.8 0 0 1 48 48Z" fill="url(#tick)"/>
 <path d="M7.5 33q.5-9 10-10.3Q21 11 32 10.5" fill="none" stroke="#fff" strokeOpacity=".75" strokeWidth="2.2" strokeLinecap="round"/><path d="M32 23v15m-6.5-6 6.5 6.5 6.5-6.5" fill="none" stroke="#fff" strokeWidth="4.2" strokeLinecap="round" strokeLinejoin="round"/>
</symbol>
<symbol id="a-card" viewBox="0 0 64 64">
 <g transform="translate(3 21) rotate(-13 29 16) scale(.53)"><path d="M0 10Q0 0 10 0h91q11 0 11 10v13q-15 8 0 16v14q0 10-10 10H10Q0 63 0 53V39q15-8 0-16Z" fill="url(#tickSide)" transform="translate(0 8)"/><path d="M0 10Q0 0 10 0h91q11 0 11 10v13q-15 8 0 16v14q0 10-10 10H10Q0 63 0 53V39q15-8 0-16Z" fill="url(#tick)" stroke="#d5f1ff" strokeWidth="2"/><path d="M76 5v54" stroke="#fff" strokeDasharray="4 7" strokeWidth="4" strokeLinecap="round"/><path d="m41 13 5.7 11.2L59.5 26l-9.3 9.3L52.5 48 41 42l-11.5 6 2.3-12.7-9.3-9.3 12.8-1.8Z" fill="#fff"/></g>
 <use href="#twinkle" transform="translate(12 11) scale(.27)" fill="url(#gold2)"/>
</symbol>
  </defs></svg>
}

/** 头图：云、流光和一张立体票券。 */
export function Scenery() {
  return <svg className="scenery" aria-hidden="true" viewBox="0 0 760 200">
    <defs>
      <path id="puff" d="M22 67a22 22 0 0 1-1.4-44 32.2 32.2 0 0 1 63 5 19.6 19.6 0 0 1 8.8 39Z" />
      <g id="cloud-art"><use href="#puff" fill="#bcd9ff" y="8" opacity=".35" filter="url(#blur-lg)" /><use href="#puff" fill="url(#cloud)" />
        <path d="M4 45q3-20 20-19Q30 3 53 3" fill="none" stroke="#fff" strokeWidth="4" opacity=".75" strokeLinecap="round" /></g>
      <linearGradient id="wind"><stop stopColor="white" stopOpacity="0" /><stop offset="63%" stopColor="white" stopOpacity=".97" /><stop offset="100%" stopColor="white" stopOpacity=".1" /></linearGradient>
      <linearGradient id="trace" x1="0" x2="1"><stop stopColor="#81b4ff" stopOpacity="0" /><stop offset="40%" stopColor="#82aaff" /><stop offset="97%" stopColor="#4285ff" /></linearGradient>
    </defs>
    <g opacity=".93" fill="none" stroke="url(#wind)"><path d="M176 213Q528 180 836 13" strokeWidth="4" /><path d="M225 206Q551 172 798 51" strokeWidth="1.5" /><path d="M308 219Q576 201 872 38" strokeWidth="19" opacity=".46" /></g>
    <use href="#cloud-art" transform="translate(602 104) scale(1.16)" opacity=".85" />
    <use href="#cloud-art" transform="translate(553 137) scale(.85)" opacity=".85" />
    <use href="#cloud-art" transform="translate(712 130) scale(1.04)" opacity=".76" />
    <use href="#cloud-art" transform="translate(277 48) scale(.56)" opacity=".94" />
    <path d="M150 128C245 170 330 176 372 132c30-34-22-52-32-20-7 30 48 50 92 14" stroke="url(#trace)" strokeWidth="2.4" fill="none" strokeDasharray="6 8" strokeLinecap="round" />
    <svg x="418" y="16" width="180" height="180" viewBox="0 0 160 160"><use href="#a-coupon" /></svg>
    <use href="#cloud-art" transform="translate(411 157) scale(.81)" opacity=".8" />
    <use href="#twinkle" transform="translate(396 44) scale(.33)" fill="#73a8ff" />
    <use href="#twinkle" transform="translate(647 62) scale(.48)" fill="url(#gold2)" />
    <use href="#twinkle" transform="translate(621 91) scale(.24)" fill="white" />
  </svg>
}
