import { create } from 'ipfs-http-client';
import { Buffer } from 'buffer';
import { CertificateMetadata } from '../types';

const auth = `Basic ${Buffer.from(
  `${import.meta.env.VITE_IPFS_PROJECT_ID}:${import.meta.env.VITE_IPFS_PROJECT_SECRET}`
).toString('base64')}`;

const client = create({
  host: 'ipfs.infura.io',
  port: 5001,
  protocol: 'https',
  headers: {
    authorization: auth,
  },
});

export const uploadToIPFS = async (file: File): Promise<string> => {
  try {
    const added = await client.add(file);
    return `${import.meta.env.VITE_IPFS_GATEWAY}/${added.path}`;
  } catch (error) {
    console.error('Error uploading file to IPFS:', error);
    throw new Error('Failed to upload file to IPFS');
  }
};

export const uploadMetadataToIPFS = async (
  metadata: CertificateMetadata
): Promise<string> => {
  try {
    const added = await client.add(JSON.stringify(metadata));
    return `${import.meta.env.VITE_IPFS_GATEWAY}/${added.path}`;
  } catch (error) {
    console.error('Error uploading metadata to IPFS:', error);
    throw new Error('Failed to upload metadata to IPFS');
  }
};