export const formatDate = (d: string) =>
  new Date(d).toLocaleDateString('id-ID', {
    dateStyle: 'long',
    timeZone: 'Asia/Jakarta',
  });
