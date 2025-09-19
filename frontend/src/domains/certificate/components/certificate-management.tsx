import React, { useState } from 'react';
import {
  Box,
  Button,
  Paper,
  TextField,
  Typography,
  CircularProgress,
} from '@mui/material';
import { useWeb3 } from '../contexts/web3-context';
import { uploadToIPFS, uploadMetadataToIPFS } from '../services/ipfs-service';
import { CertificateMetadata } from '../types';
import { ethers } from 'ethers';
import CertificateVerificationABI from '../../../blockchain/artifacts/contracts/CertificateVerification.sol/CertificateVerification.json';

interface IssueCertificateFormProps {
  studentId: string;
  name: string;
  course: string;
  grade: string;
  achievementType: string;
  certificateImage: File | null;
}

const initialFormState: IssueCertificateFormProps = {
  studentId: '',
  name: '',
  course: '',
  grade: '',
  achievementType: '',
  certificateImage: null,
};

export const CertificateManagement: React.FC = () => {
  const { account, signer } = useWeb3();
  const [form, setForm] = useState<IssueCertificateFormProps>(initialFormState);
  const [isLoading, setIsLoading] = useState(false);

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setForm((prev) => ({ ...prev, [name]: value }));
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      setForm((prev) => ({ ...prev, certificateImage: e.target.files![0] }));
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!account || !signer || !form.certificateImage) return;

    setIsLoading(true);
    try {
      // 1. Upload certificate image to IPFS
      const imageUrl = await uploadToIPFS(form.certificateImage);

      // 2. Create and upload metadata
      const metadata: CertificateMetadata = {
        name: form.name,
        description: `Certificate of ${form.achievementType} for ${form.course}`,
        image: imageUrl,
        attributes: {
          course: form.course,
          grade: form.grade,
          issueDate: new Date().toISOString(),
          achievementType: form.achievementType,
        },
      };
      const metadataUrl = await uploadMetadataToIPFS(metadata);

      // 3. Calculate certificate hash
      const certificateHash = ethers.utils.keccak256(
        ethers.utils.toUtf8Bytes(JSON.stringify(metadata))
      );

      // 4. Issue certificate on blockchain
      const contract = new ethers.Contract(
        import.meta.env.VITE_CONTRACT_ADDRESS,
        CertificateVerificationABI.abi,
        signer
      );

      const tx = await contract.issueCertificate(
        form.studentId,
        certificateHash,
        metadataUrl,
        account
      );
      await tx.wait();

      // Reset form
      setForm(initialFormState);
      alert('Certificate issued successfully!');
    } catch (error) {
      console.error('Error issuing certificate:', error);
      alert('Failed to issue certificate');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Box component={Paper} sx={{ p: 3, maxWidth: 600, mx: 'auto', mt: 4 }}>
      <Typography variant="h5" gutterBottom>
        Issue New Certificate
      </Typography>
      <form onSubmit={handleSubmit}>
        <TextField
          fullWidth
          margin="normal"
          label="Student ID"
          name="studentId"
          value={form.studentId}
          onChange={handleInputChange}
          required
        />
        <TextField
          fullWidth
          margin="normal"
          label="Certificate Name"
          name="name"
          value={form.name}
          onChange={handleInputChange}
          required
        />
        <TextField
          fullWidth
          margin="normal"
          label="Course"
          name="course"
          value={form.course}
          onChange={handleInputChange}
          required
        />
        <TextField
          fullWidth
          margin="normal"
          label="Grade"
          name="grade"
          value={form.grade}
          onChange={handleInputChange}
          required
        />
        <TextField
          fullWidth
          margin="normal"
          label="Achievement Type"
          name="achievementType"
          value={form.achievementType}
          onChange={handleInputChange}
          required
        />
        <Button
          variant="contained"
          component="label"
          sx={{ mt: 2, mb: 2 }}
          fullWidth
        >
          Upload Certificate Image
          <input
            type="file"
            hidden
            accept="image/*"
            onChange={handleFileChange}
            required
          />
        </Button>
        {form.certificateImage && (
          <Typography variant="body2" sx={{ mb: 2 }}>
            Selected file: {form.certificateImage.name}
          </Typography>
        )}
        <Button
          type="submit"
          variant="contained"
          color="primary"
          fullWidth
          disabled={isLoading || !account}
          sx={{ mt: 2 }}
        >
          {isLoading ? <CircularProgress size={24} /> : 'Issue Certificate'}
        </Button>
      </form>
    </Box>
  );
};